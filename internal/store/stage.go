// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/stage.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/quran"
	"github.com/lex0de/shiapedia/internal/quran"
)

// ImportRun exposes administrative identity/reports, never staging text over HTTP.
type ImportRun struct {
	ID, SourceID, EditionID, Version       string
	ArtifactSHA256                         string
	ArtifactBytes                          int64
	ParserVersion, RegistrySHA256          string
	Specification                          catalog.Source
	State, CreatedAt, Report, ReportSHA256 string
	Synthetic                              bool
	ReleaseID, FrontMatter                 string
}

// ImportRun reads a bounded persisted report and immutable artifact identity.
func (s *Store) ImportRun(ctx context.Context, id string) (ImportRun, error) {
	var run ImportRun
	var specification string
	if !catalog.ValidID(id) {
		return run, sql.ErrNoRows
	}
	err := s.db.QueryRowContext(ctx, query("import-run"), id).Scan(&run.ID, &run.SourceID, &run.EditionID, &run.Version, &run.ArtifactSHA256, &run.ArtifactBytes, &run.ParserVersion, &run.RegistrySHA256, &specification, &run.State, &run.CreatedAt, &run.Report, &run.ReportSHA256, &run.Synthetic, &run.ReleaseID, &run.FrontMatter)
	if err != nil {
		return run, err
	}
	if len(specification) > 256<<10 || len(run.Report) > 1<<20 {
		return run, ingest.ErrIntegrity
	}
	if err := json.Unmarshal([]byte(specification), &run.Specification); err != nil {
		return run, err
	}
	return run, nil
}

// ImportRuns lists at most one hundred metadata-only administrative records.
func (s *Store) ImportRuns(ctx context.Context) ([]map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, query("import-list"))
	if err != nil {
		return nil, err
	}
	var result []map[string]string
	for rows.Next() {
		var id, state, source, hash string
		if err := rows.Scan(&id, &state, &source, &hash); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, map[string]string{"run": id, "state": state, "source": source, "report_sha256": hash})
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

func (s *Store) checkImportSource(ctx context.Context, source catalog.Source, registry string) error {
	if !s.write {
		return ingest.ErrPermission
	}
	if err := s.CheckSchema(ctx); err != nil {
		return err
	}
	if err := ingest.CheckSource(source); err != nil {
		return err
	}
	if err := s.CheckImportWithdrawal(ctx, source); err != nil {
		return err
	}
	if source.LocalEdition() == nil && !source.Quran.Synthetic && (source.Acquisition.Parser == nil || *source.Acquisition.Parser != parser.VersionFor(source.Quran.Format)) {
		return fmt.Errorf("%w: registry/parser version mismatch", ingest.ErrIntegrity)
	}
	development, _, hash, err := s.State(ctx)
	if err != nil {
		return err
	}
	if hash != registry {
		return fmt.Errorf("%w: registry changed", ingest.ErrIntegrity)
	}
	if source.Synthetic() {
		if !development || !(strings.HasPrefix(source.ID, "synthetic-quran-") || source.LocalEdition() != nil && strings.HasPrefix(source.ID, "synthetic-")) {
			return ingest.ErrPermission
		}
	} else if development || strings.HasPrefix(source.ID, "synthetic-") {
		return ingest.ErrPermission
	}
	if !source.Synthetic() {
		var original []byte
		if err := s.db.QueryRowContext(ctx, query("registry-current-snapshot"), registry).Scan(&original); err != nil {
			return err
		}
		if ingest.Hash(original) != registry {
			return ingest.ErrIntegrity
		}
		r, err := catalog.Parse(original)
		if err != nil {
			return err
		}
		found := false
		for _, candidate := range r.Sources {
			if candidate.ID == source.ID {
				expected, _ := json.Marshal(candidate)
				actual, _ := json.Marshal(source)
				found = string(expected) == string(actual)
				break
			}
		}
		if !found {
			return fmt.Errorf("%w: source differs from the pinned registry snapshot", ingest.ErrIntegrity)
		}
	}
	return nil
}

// StageImport retains private validated rows/reports but never publishes them.
func (s *Store) StageImport(ctx context.Context, registry string, source catalog.Source, artifact ingest.Artifact, dryRun bool) (ImportRun, error) {
	if source.LocalEdition() != nil {
		return s.stageHadith(ctx, registry, source, artifact, dryRun)
	}
	var run ImportRun
	if err := s.checkImportSource(ctx, source, registry); err != nil {
		return run, err
	}
	if artifact.SHA256 != source.Quran.SHA256 || artifact.Bytes != source.Quran.Bytes {
		return run, ingest.ErrIntegrity
	}
	if err := ingest.VerifyArtifact(ctx, s.dir, artifact); err != nil {
		return run, err
	}
	specification, err := json.Marshal(source)
	if err != nil {
		return run, err
	}
	if !dryRun {
		var id string
		err := s.db.QueryRowContext(ctx, query("import-find-identity"), source.ID, artifact.SHA256, parser.VersionFor(source.Quran.Format), string(specification)).Scan(&id)
		if err == nil {
			return s.ImportRun(ctx, id)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return run, err
		}
	}
	id, err := ingest.NewID()
	if err != nil {
		return run, err
	}
	created := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return run, err
	}
	defer tx.Rollback()
	if source.Quran.Synthetic {
		public, err := json.Marshal(source.Public())
		if err != nil {
			return run, err
		}
		if _, err := tx.ExecContext(ctx, query("quran-synthetic-source"), source.ID, string(public)); err != nil {
			return run, err
		}
		p := source.Rights.Permissions
		if _, err := tx.ExecContext(ctx, query("grant-upsert"), source.ID, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "Synthetic Quran structure only; never a production grant"); err != nil {
			return run, err
		}
	}
	if _, err := tx.ExecContext(ctx, query("import-insert"), id, source.ID, source.Quran.EditionID, source.Quran.Version, artifact.SHA256, artifact.Bytes, parser.VersionFor(source.Quran.Format), registry, string(specification), created, source.Quran.Synthetic); err != nil {
		return run, err
	}
	report := ingest.Report{RunID: id, SourceID: source.ID, EditionID: source.Quran.EditionID, Version: source.Quran.Version, ArtifactSHA256: artifact.SHA256, ArtifactBytes: artifact.Bytes, ParserVersion: parser.VersionFor(source.Quran.Format), RegistrySHA256: registry}
	f, err := ingest.OpenArtifact(s.dir, artifact)
	if err != nil {
		return run, err
	}
	insert, err := tx.PrepareContext(ctx, query("stage-insert"))
	if err != nil {
		return run, errors.Join(err, f.Close())
	}
	front, validationErr := ingest.Validate(ctx, f, source.Quran, &report, func(v quran.Verse) error {
		notes, err := json.Marshal(v.Notes)
		if err != nil {
			return err
		}
		_, err = insert.ExecContext(ctx, id, v.Surah, v.Ayah, v.Text, v.Header, string(notes), v.UpstreamID, ingest.RecordHash(v))
		return err
	})
	if err := errors.Join(f.Close(), insert.Close()); err != nil {
		return run, err
	}
	state := "awaiting-review"
	if dryRun {
		state = "dry-run"
	}
	if validationErr != nil {
		state = "validation-failed"
		report.Valid = false
		report.Error = validationErr.Error()
	}
	if validationErr == nil {
		if err := s.compareImport(ctx, tx, id, source, &report); err != nil {
			return run, err
		}
	}
	b, err := json.MarshalIndent(report, "", "\t")
	if err != nil {
		return run, err
	}
	b = append(b, '\n')
	if _, err := tx.ExecContext(ctx, query("import-finish"), state, string(b), ingest.Hash(b), front, id); err != nil {
		return run, err
	}
	if err := tx.Commit(); err != nil {
		return run, err
	}
	run, err = s.ImportRun(ctx, id)
	if err != nil {
		return run, err
	}
	if validationErr != nil {
		return run, fmt.Errorf("%w: run %s: %v", ingest.ErrIntegrity, id, validationErr)
	}
	return run, nil
}

func (s *Store) compareImport(ctx context.Context, tx *sql.Tx, id string, source catalog.Source, report *ingest.Report) error {
	var previous string
	if err := tx.QueryRowContext(ctx, query("import-active-specification"), source.Quran.EditionID).Scan(&previous); err == nil {
		current, _ := json.Marshal(source)
		report.Diff.MetadataChanged = previous != string(current)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Diff hashes/fields by explicit keys; this is not positional bilingual alignment.
	type fields struct{ body, notes, header string }
	existing := map[string]fields{}
	rows, err := tx.QueryContext(ctx, query("quran-active-records"), source.Quran.EditionID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var surah, ayah int
		var v fields
		if err := rows.Scan(&surah, &ayah, &v.body, &v.notes, &v.header); err != nil {
			return errors.Join(err, rows.Close())
		}
		existing[fmt.Sprintf("%d:%d", surah, ayah)] = v
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	rows, err = tx.QueryContext(ctx, query("stage-read"), id)
	if err != nil {
		return err
	}
	for rows.Next() {
		v, _, err := scanStaged(rows)
		if err != nil {
			return errors.Join(err, rows.Close())
		}
		key := v.Key()
		old, ok := existing[key]
		if !ok {
			report.Diff.Added++
			report.Diff.AddedKeys = append(report.Diff.AddedKeys, key)
		} else {
			if old.body != v.Text {
				report.Diff.ChangedText++
				report.Diff.ChangedTextKeys = append(report.Diff.ChangedTextKeys, key)
			}
			if old.notes != strings.Join(v.Notes, "\x00") {
				report.Diff.ChangedNotes++
				report.Diff.ChangedNoteKeys = append(report.Diff.ChangedNoteKeys, key)
			}
			if old.header != v.Header {
				report.Diff.ChangedHeaders++
				report.Diff.ChangedHeaderKeys = append(report.Diff.ChangedHeaderKeys, key)
			}
			delete(existing, key)
		}
	}
	report.Diff.Removed = len(existing)
	for key := range existing {
		report.Diff.RemovedKeys = append(report.Diff.RemovedKeys, key)
	}
	sort.Strings(report.Diff.RemovedKeys)
	return errors.Join(rows.Err(), rows.Close())
}

func scanStaged(row scanner) (quran.Verse, string, error) {
	var v quran.Verse
	var notes, hash string
	err := row.Scan(&v.Surah, &v.Ayah, &v.Text, &v.Header, &notes, &v.UpstreamID, &hash)
	if err != nil {
		return v, hash, err
	}
	if err := json.Unmarshal([]byte(notes), &v.Notes); err != nil {
		return v, hash, err
	}
	if ingest.RecordHash(v) != hash {
		return v, hash, fmt.Errorf("%w: staged original changed", ingest.ErrIntegrity)
	}
	return v, hash, nil
}

func (s *Store) validateRun(ctx context.Context, run ImportRun, current catalog.Source, registry string) error {
	if err := s.checkImportSource(ctx, current, registry); err != nil {
		return err
	}
	return s.validateEvidence(ctx, run, current)
}

func (s *Store) validateEvidence(ctx context.Context, run ImportRun, current catalog.Source) error {
	if current.LocalEdition() != nil {
		return s.validateHadithEvidence(ctx, run, current)
	}
	if run.Synthetic != current.Quran.Synthetic || run.SourceID != current.ID || run.EditionID != current.Quran.EditionID || run.ParserVersion != parser.VersionFor(current.Quran.Format) || run.Version != current.Quran.Version || run.ArtifactSHA256 != current.Quran.SHA256 || run.ArtifactBytes != current.Quran.Bytes {
		return ingest.ErrIntegrity
	}
	pinned, _ := json.Marshal(run.Specification)
	active, _ := json.Marshal(current)
	if string(pinned) != string(active) || ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
		return fmt.Errorf("%w: specification/report changed; create a new run", ingest.ErrIntegrity)
	}
	var expected ingest.Report
	if err := json.Unmarshal([]byte(run.Report), &expected); err != nil {
		return err
	}
	if !expected.Valid || expected.RunID != run.ID || expected.SourceID != run.SourceID || expected.EditionID != run.EditionID || expected.Version != run.Version || expected.ParserVersion != run.ParserVersion || expected.RegistrySHA256 != run.RegistrySHA256 || expected.ArtifactSHA256 != run.ArtifactSHA256 || expected.ArtifactBytes != run.ArtifactBytes {
		return ingest.ErrIntegrity
	}
	artifact := ingest.Artifact{SHA256: run.ArtifactSHA256, Bytes: run.ArtifactBytes, Path: "artifacts/sha256/" + run.ArtifactSHA256}
	if err := ingest.VerifyArtifact(ctx, s.dir, artifact); err != nil {
		return err
	}
	f, err := ingest.OpenArtifact(s.dir, artifact)
	if err != nil {
		return err
	}
	var actual ingest.Report
	front, validationErr := ingest.Validate(ctx, f, current.Quran, &actual, func(quran.Verse) error { return nil })
	if err := errors.Join(validationErr, f.Close()); err != nil {
		return fmt.Errorf("%w: %v", ingest.ErrIntegrity, err)
	}
	if actual.DatasetSHA256 != expected.DatasetSHA256 || actual.FrontMatterSHA256 != expected.FrontMatterSHA256 || front != run.FrontMatter {
		return ingest.ErrIntegrity
	}
	// Independently validate persisted staging, not just the retained artifact.
	rows, err := s.db.QueryContext(ctx, query("stage-read"), run.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	digest := sha256.New()
	for rows.Next() {
		v, hash, err := scanStaged(rows)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(digest, v.Key()+"\x00"+hash+"\n"); err != nil {
			return err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != 6236 || fmt.Sprintf("%x", digest.Sum(nil)) != expected.DatasetSHA256 {
		return ingest.ErrIntegrity
	}
	return nil
}

// ApproveImport records only an explicitly named operator's exact-artifact review.
func (s *Store) ApproveImport(ctx context.Context, id, reportHash, reviewer string, attest, authorize bool, current catalog.Source, registry string) error {
	if strings.TrimSpace(reviewer) == "" || len(reviewer) > 160 || !attest || !authorize {
		return fmt.Errorf("%w: named review, attestation and publication authorization required", ingest.ErrPermission)
	}
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	if run.State != "awaiting-review" || reportHash != run.ReportSHA256 {
		return fmt.Errorf("%w: unreviewable state or report hash", ingest.ErrIntegrity)
	}
	if err := s.validateRun(ctx, run, current, registry); err != nil {
		return err
	}
	return s.recordReview(ctx, run, reviewer, "Qualified editorial review. Operator attests exact text, notes, conventions, attributions and source conditions were reviewed and authorizes publication")
}

func (s *Store) recordReview(ctx context.Context, run ImportRun, reviewer, attestation string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var approved string
	err = tx.QueryRowContext(ctx, `UPDATE import_runs SET state='approved' WHERE id=? AND state='awaiting-review' AND report_hash=? AND report=? RETURNING id`, run.ID, run.ReportSHA256, run.Report).Scan(&approved)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: the report or review state changed", ingest.ErrIntegrity)
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, query("import-review"), run.ID, run.ReportSHA256, reviewer, time.Now().UTC().Format(time.RFC3339), run.Synthetic, attestation); err != nil {
		return err
	}
	return tx.Commit()
}

// RevalidateImport checks retained evidence without changing its report or review.
func (s *Store) RevalidateImport(ctx context.Context, id string, current catalog.Source, registry string) error {
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	return s.validateRun(ctx, run, current, registry)
}
