// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/migrate.go

package store

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/quran"
)

//go:embed migrations/001_catalog.sql
var migration string

//go:embed migrations/*.sql
var migrationFiles embed.FS

func migrations() ([]string, error) {
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	var result []string
	for i, entry := range entries {
		if !strings.HasPrefix(entry.Name(), fmt.Sprintf("%03d_", i+1)) || !strings.HasSuffix(entry.Name(), ".sql") {
			return nil, fmt.Errorf("invalid embedded migration sequence")
		}
		b, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return nil, err
		}
		result = append(result, string(b))
	}
	return result, nil
}

//go:embed queries.sql
var queryFile string

//go:embed quran.sql
var quranQueries string

//go:embed hadith.sql
var hadithQueries string

//go:embed dua.sql
var duaQueries string

//go:embed books.sql
var bookQueries string

//go:embed dossiers.sql
var dossierQueries string

var namedQueries = func() map[string]string {
	result := make(map[string]string)
	for _, file := range []string{queryFile, quranQueries, hadithQueries, duaQueries, bookQueries, dossierQueries} {
		for _, section := range strings.Split(file, "-- name: ")[1:] {
			key, body, _ := strings.Cut(section, "\n")
			result[strings.TrimSpace(key)] = body
		}
	}
	return result
}()

func query(name string) string { return namedQueries[name] }

func migrationHash() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(migration))) }

// CheckSchema rejects pending, modified and newer migration histories.
func (s *Store) CheckSchema(ctx context.Context) error {
	version, err := s.history(ctx)
	if err != nil {
		return err
	}
	sequence, err := migrations()
	if err != nil {
		return err
	}
	if version != len(sequence) {
		return fmt.Errorf("%w: explicit migrate required", ErrIntegrity)
	}
	return nil
}

func (s *Store) history(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, query("tables"))
	if err != nil {
		return 0, err
	}
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return 0, errors.Join(err, rows.Close())
		}
		names = append(names, name)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return 0, err
	}
	if len(names) == 0 {
		return 0, nil
	}
	found := false
	for _, name := range names {
		found = found || name == "schema_migrations"
	}
	if !found {
		return 0, fmt.Errorf("%w: unrecognized database; no migration history", ErrIntegrity)
	}
	rows, err = s.db.QueryContext(ctx, query("history"))
	if err != nil {
		return 0, err
	}
	sequence, err := migrations()
	if err != nil {
		return 0, errors.Join(err, rows.Close())
	}
	count := 0
	for rows.Next() {
		var version int
		var hash string
		if err := rows.Scan(&version, &hash); err != nil {
			return 0, errors.Join(err, rows.Close())
		}
		count++
		if version != count || version > len(sequence) || hash != fmt.Sprintf("%x", sha256.Sum256([]byte(sequence[version-1]))) {
			return 0, errors.Join(fmt.Errorf("%w: incompatible migration history", ErrIntegrity), rows.Close())
		}
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, fmt.Errorf("%w: empty migration history in nonempty database", ErrIntegrity)
	}
	return count, nil
}

// Migrate applies embedded SQL and registry metadata in one transaction.
// Existing changes require a verified, closed-file backup under the held lock.
func (s *Store) Migrate(ctx context.Context, registry *catalog.Registry, appVersion string) error {
	return s.migrate(ctx, registry, appVersion, true)
}

func (s *Store) migrate(ctx context.Context, registry *catalog.Registry, appVersion string, preserveSnapshot bool) error {
	if !s.write {
		return fmt.Errorf("maintenance mode required")
	}
	version, err := s.history(ctx)
	if err != nil {
		return err
	}
	sequence, err := migrations()
	if err != nil {
		return err
	}
	preserved, err := s.unchangedAdmissions(ctx, version, registry)
	if err != nil {
		return err
	}
	if version > 0 {
		_, _, hash, err := s.State(ctx)
		if err != nil {
			return err
		}
		if hash == registry.Hash && version == len(sequence) {
			return nil
		}
		if preserveSnapshot {
			var ledger WithdrawalLedger
			if s.ledger != nil {
				ledger = s.ledger.data
			}
			if _, err := s.backupMaterials(ctx, registry, ledger); err != nil {
				return fmt.Errorf("pre-migration storage review: %w", err)
			}
			if err := s.backup(ctx, appVersion); err != nil {
				return fmt.Errorf("pre-migration backup: %w", err)
			}
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if version == 0 {
		if _, err := tx.ExecContext(ctx, query("history-create")); err != nil {
			return err
		}
	}
	for i := version; i < len(sequence); i++ {
		if _, err := tx.ExecContext(ctx, sequence[i]); err != nil {
			return fmt.Errorf("migration %03d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, query("history-insert"), i+1, fmt.Sprintf("%x", sha256.Sum256([]byte(sequence[i]))), time.Now().UTC().Format(time.RFC3339Nano), appVersion); err != nil {
			return err
		}
	}
	if len(sequence) >= 2 {
		surahs, err := quran.Catalogue()
		if err != nil {
			return err
		}
		for _, surah := range surahs {
			if _, err := tx.ExecContext(ctx, query("quran-surah-insert"), surah.Number, surah.Count, surah.Arabic, surah.Latin, surah.English, surah.Classification); err != nil {
				return err
			}
		}
	}
	if version < 5 {
		if err := seedScholars(ctx, tx); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, query("registry-disable")); err != nil {
		return err
	}
	for _, source := range registry.Sources {
		public, err := json.Marshal(source.Public())
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, query("source-upsert"), source.ID, source.Status, string(public)); err != nil {
			return err
		}
		p := source.Rights.Permissions
		if _, err := tx.ExecContext(ctx, query("grant-upsert"), source.ID, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "registry-sha256:"+registry.Hash); err != nil {
			return err
		}
		if preserved[source.ID] {
			if _, err := tx.ExecContext(ctx, `UPDATE sources SET status='approved',enabled=1 WHERE id=? AND synthetic=0`, source.ID); err != nil {
				return err
			}
		}
		if source.Quran != nil && source.Quran.RequiresCurrent {
			verified, err := time.Parse(time.RFC3339, source.Quran.VerifiedAt)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, query("quran-check-initial"), source.ID, source.Quran.Version, source.Quran.VerifiedAt, verified.Add(24*time.Hour).UTC().Format(time.RFC3339)); err != nil {
				return err
			}
		}
	}
	if err := seedWritingCatalogue(ctx, tx); err != nil {
		return err
	}
	if err := seedIslamQA(ctx, tx, registry); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, query("registry-update"), registry.Hash); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, query("registry-snapshot"), registry.Hash, registry.Snapshot()); err != nil {
		return err
	}
	if len(sequence) >= 2 {
		for _, c := range hadith.Collections() {
			if _, err := tx.ExecContext(ctx, query("hadith-collection"), c.ID, c.Arabic, c.Title, c.Compiler, collectionEvidence(c.ID)); err != nil {
				return err
			}
		}
		if err := rebuild(ctx, tx); err != nil {
			return err
		}
	}
	if len(sequence) >= 9 {
		if err := seedImami(ctx, tx, registry); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// State exposes the development marker, catalogue generation and registry hash.
func (s *Store) State(ctx context.Context) (bool, int64, string, error) {
	var development bool
	var generation int64
	var hash string
	err := s.db.QueryRowContext(ctx, query("state")).Scan(&development, &generation, &hash)
	return development, generation, hash, err
}

// CheckRegistry refuses serving stale permission snapshots after manifest changes.
func (s *Store) CheckRegistry(ctx context.Context, r *catalog.Registry) error {
	_, _, hash, err := s.State(ctx)
	if err != nil {
		return err
	}
	if hash != r.Hash {
		return fmt.Errorf("%w: registry changed; stop service and run migrate", ErrIntegrity)
	}
	return nil
}

func (s *Store) backup(ctx context.Context, appVersion string) error {
	version, err := s.history(ctx)
	if err != nil {
		return err
	}
	sequence, err := migrations()
	if err != nil {
		return err
	}
	var schema []string
	for _, body := range sequence[:version] {
		schema = append(schema, ingest.Hash([]byte(body)))
	}
	var artifacts []ingest.Artifact
	if version >= 2 {
		rows, err := s.db.QueryContext(ctx, query("backup-artifacts"))
		if err != nil {
			return err
		}
		for rows.Next() {
			var a ingest.Artifact
			var allowed string
			if err := rows.Scan(&a.SHA256, &a.Bytes, &allowed); err != nil {
				return errors.Join(err, rows.Close())
			}
			if allowed != "allow" {
				return errors.Join(fmt.Errorf("%w: artifact backup storage permission", ingest.ErrPermission), rows.Close())
			}
			a.Path = "artifacts/sha256/" + a.SHA256
			artifacts = append(artifacts, a)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
	}
	var busy, log, checkpointed int
	if err := s.db.QueryRowContext(ctx, query("wal-checkpoint")).Scan(&busy, &log, &checkpointed); err != nil {
		return err
	}
	if busy != 0 {
		return fmt.Errorf("WAL checkpoint busy")
	}
	if err := s.db.Close(); err != nil {
		return err
	}
	s.db = nil
	if err := s.root.MkdirAll("backups", 0700); err != nil {
		return err
	}
	name := "backups/pre-migrate-" + time.Now().UTC().Format("20060102T150405.000000000") + ".sqlite"
	input, err := s.root.Open("library.sqlite")
	if err != nil {
		return err
	}
	output, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.Join(err, input.Close())
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(output, hash), input)
	err = errors.Join(copyErr, output.Sync(), output.Close(), input.Close())
	if err != nil {
		return err
	}
	// Re-read the actual backup, not just the bytes fed to the writer.
	check, err := s.root.Open(name)
	if err != nil {
		return err
	}
	actual := sha256.New()
	_, err = io.Copy(actual, check)
	err = errors.Join(err, check.Close())
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", actual.Sum(nil)) != fmt.Sprintf("%x", hash.Sum(nil)) {
		return fmt.Errorf("%w: backup hash mismatch", ErrIntegrity)
	}
	// A stopped database snapshot also retains each referenced immutable artifact.
	for _, a := range artifacts {
		if err := ingest.VerifyArtifact(ctx, s.dir, a); err != nil {
			return err
		}
		if err := s.root.MkdirAll(name+".artifacts", 0700); err != nil {
			return err
		}
		input, err := ingest.OpenArtifact(s.dir, a)
		if err != nil {
			return err
		}
		output, err := s.root.OpenFile(name+".artifacts/"+a.SHA256, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return errors.Join(err, input.Close())
		}
		digest := sha256.New()
		n, copyErr := io.Copy(io.MultiWriter(output, digest), input)
		err = errors.Join(copyErr, output.Sync(), output.Close(), input.Close())
		if err != nil {
			return err
		}
		if n != a.Bytes || fmt.Sprintf("%x", digest.Sum(nil)) != a.SHA256 {
			return fmt.Errorf("%w: backup artifact hash", ErrIntegrity)
		}
	}
	notice := struct {
		Format, Application, DatabaseSHA256 string
		Schema                              []string
		Artifacts                           []ingest.Artifact
	}{"salafipedia-stopped-backup-v2", appVersion, fmt.Sprintf("%x", hash.Sum(nil)), schema, artifacts}
	b, err := json.MarshalIndent(notice, "", "\t")
	if err != nil {
		return err
	}
	f, err := s.root.OpenFile(name+".json", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(b)
	if err := errors.Join(writeErr, f.Sync(), f.Close()); err != nil {
		return err
	}
	s.db, err = openDB(ctx, s.dir+"/library.sqlite", true)
	return err
}

// Verify checks originals, projections, foreign keys, FTS content and schema.
// FTS integrity commands require the exclusive CLI handle, never the reader.
func (s *Store) Verify(ctx context.Context) error {
	if err := s.CheckSchema(ctx); err != nil {
		return err
	}
	return s.verifyContents(ctx)
}

// verifyContents also verifies compatible, immutable schema-008 backup snapshots.
// Live libraries must pass CheckSchema through Verify before use.
func (s *Store) verifyContents(ctx context.Context) error {
	var integrity string
	if err := s.db.QueryRowContext(ctx, query("integrity")).Scan(&integrity); err != nil {
		return err
	}
	if integrity != "ok" {
		return fmt.Errorf("%w: SQLite integrity", ErrIntegrity)
	}
	rows, err := s.db.QueryContext(ctx, query("foreign-keys"))
	if err != nil {
		return err
	}
	has := rows.Next()
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return err
	}
	if has {
		return fmt.Errorf("%w: foreign key violation", ErrIntegrity)
	}
	rows, err = s.db.QueryContext(ctx, query("original-check"))
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var text, hash string
		if err := rows.Scan(&id, &text, &hash); err != nil {
			return errors.Join(err, rows.Close())
		}
		if !utf8.ValidString(text) || fmt.Sprintf("%x", sha256.Sum256([]byte(text))) != hash {
			return errors.Join(fmt.Errorf("%w: original hash", ErrIntegrity), rows.Close())
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if err := s.verifyProjections(ctx); err != nil {
		return err
	}
	_, _, currentHash, err := s.State(ctx)
	if err != nil {
		return err
	}
	rows, err = s.db.QueryContext(ctx, query("registry-check"))
	if err != nil {
		return err
	}
	currentFound := false
	for rows.Next() {
		var hash string
		var original []byte
		if err := rows.Scan(&hash, &original); err != nil {
			return errors.Join(err, rows.Close())
		}
		if fmt.Sprintf("%x", sha256.Sum256(original)) != hash {
			return errors.Join(fmt.Errorf("%w: registry snapshot hash", ErrIntegrity), rows.Close())
		}
		currentFound = currentFound || hash == currentHash
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if !currentFound {
		return fmt.Errorf("%w: current registry snapshot missing", ErrIntegrity)
	}
	if s.write {
		for _, name := range []string{"fts-check-original", "fts-check-normalized"} {
			if _, err := s.db.ExecContext(ctx, query(name)); err != nil {
				return fmt.Errorf("%w: %s: %v", ErrIntegrity, name, err)
			}
		}
	}
	if err := s.verifyQuran(ctx); err != nil {
		return err
	}
	if err := s.verifyHadith(ctx); err != nil {
		return err
	}
	if err := s.verifyRetainedEvidence(ctx); err != nil {
		return err
	}
	if err := s.verifyScholarlyLocators(ctx); err != nil {
		return err
	}
	return s.verifyDossiers(ctx)
}

func collectionEvidence(id string) string {
	for _, c := range hadith.PrimaryCollections() {
		if c.ID == id {
			return "https://thaqalayn.com/"
		}
	}
	return "https://sunnah.com/"
}
