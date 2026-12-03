// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/promote.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/quran"
	"github.com/lex0de/salafipedia/internal/search"
)

// PromoteImport atomically publishes one reviewed complete independent edition.
func (s *Store) PromoteImport(ctx context.Context, id string, current catalog.Source, registry string) error {
	if current.LocalEdition() != nil {
		return s.promoteHadith(ctx, id, current, registry)
	}
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	if err := s.validateRun(ctx, run, current, registry); err != nil {
		return err
	}
	if !current.Rights.Permissions.Allows("store", "index", "display") {
		return ingest.ErrPermission
	}
	if run.State == "published" {
		return nil
	}
	if run.State != "approved" {
		return fmt.Errorf("%w: exact report has not been approved", ingest.ErrPermission)
	}
	var review int64
	if err := s.db.QueryRowContext(ctx, query("import-approved"), id, run.ReportSHA256, run.Synthetic).Scan(&review); err != nil {
		return fmt.Errorf("%w: matching review missing", ingest.ErrPermission)
	}
	q := current.Quran
	language := "ar"
	if q.Role == "translation" {
		language = "en"
	}
	if q.Role == "transliteration" {
		language = "ar-Latn"
	}
	if q.RequiresCurrent {
		version, _, until, err := s.SourceCheck(ctx, current.ID)
		pending, pendingErr := s.restoreProviderPending(ctx, current.ID)
		if err != nil || pendingErr != nil || pending || version != q.Version || until <= time.Now().UTC().Format(time.RFC3339) {
			return fmt.Errorf("%w: current provider version check required", ingest.ErrPermission)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exec := func(name string, args ...any) error { _, err := tx.ExecContext(ctx, query(name), args...); return err }
	work := "quran-work-" + q.Role
	if err := exec("quran-work", work, "Quran: "+q.Role); err != nil {
		return err
	}
	if err := exec("quran-edition", q.EditionID, work, current.ID, current.Title, language, "Provider digital edition; print publication details not independently established"); err != nil {
		return err
	}
	if err := exec("quran-conventions", q.EditionID, q.Role, q.Conventions, q.Notice, q.RequiresCurrent); err != nil {
		return err
	}
	var source, lang, role, scheme string
	if err := tx.QueryRowContext(ctx, query("quran-compatibility"), q.EditionID).Scan(&source, &lang, &role, &scheme); err != nil {
		return err
	}
	if source != current.ID || lang != language || role != q.Role || scheme != "hafs-6236" {
		return fmt.Errorf("%w: incompatible edition ownership/conventions", ingest.ErrIntegrity)
	}
	for i, name := range current.Translators {
		agent := "quran-translator-" + ingest.Hash([]byte(name))[:20]
		if err := exec("quran-agent", agent, name, run.Synthetic); err != nil {
			return err
		}
		if err := exec("quran-translator", q.EditionID, agent); err != nil {
			return fmt.Errorf("translator %d: %w", i, err)
		}
	}
	p := current.Rights.Permissions
	if err := exec("quran-grant-remove", q.EditionID); err != nil {
		return err
	}
	if err := exec("quran-grant", current.ID, q.EditionID, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "Exact reviewed report: "+run.ReportSHA256); err != nil {
		return err
	}
	revision, artifact, release := "revision-"+id, "artifact-"+id, "release-"+id
	now := time.Now().UTC().Format(time.RFC3339)
	if err := exec("quran-revision", revision, current.ID, q.Version, registry, run.CreatedAt); err != nil {
		return err
	}
	if err := exec("quran-artifact", artifact, revision, run.ArtifactSHA256, run.ArtifactBytes, q.Format, "artifacts/sha256/"+run.ArtifactSHA256, run.ParserVersion); err != nil {
		return err
	}
	if err := exec("fixture-release", release, q.EditionID, current.ID, revision); err != nil {
		return err
	}
	if err := exec("quran-details", release, q.Notice, run.FrontMatter, q.Conventions); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, query("stage-read"), id)
	if err != nil {
		return err
	}
	surahs, err := quran.Catalogue()
	if err != nil {
		return errors.Join(err, rows.Close())
	}
	for rows.Next() {
		v, _, err := scanStaged(rows)
		if err != nil {
			return errors.Join(err, rows.Close())
		}
		document := fmt.Sprintf("quran-%s-%03d-%03d", q.EditionID, v.Surah, v.Ayah)
		version := document + "-" + id
		if !catalog.ValidID(version) {
			return errors.Join(fmt.Errorf("edition identifier too long for stable document identity"), rows.Close())
		}
		if err := exec("quran-document", document, q.EditionID, v.Key()); err != nil {
			return errors.Join(err, rows.Close())
		}
		url := current.URL
		if q.Role == "arabic" {
			url = "https://tanzil.net/#" + v.Key()
		}
		if q.Role == "translation" {
			url = fmt.Sprintf("https://quranenc.com/api/v1/translation/aya/english_hilali_khan/%d/%d", v.Surah, v.Ayah)
		}
		if run.Synthetic {
			url = ""
		}
		if err := exec("fixture-version", version, document, q.EditionID, release, revision, artifact, surahs[v.Surah-1].Latin+" "+v.Key()+" · "+current.Title, url, v.Key()); err != nil {
			return errors.Join(err, rows.Close())
		}
		if err := exec("quran-verse-insert", version, release, v.Surah, v.Ayah, v.UpstreamID); err != nil {
			return errors.Join(err, rows.Close())
		}
		if err := exec("fixture-citation", "cite-"+version, version, v.Key()); err != nil {
			return errors.Join(err, rows.Close())
		}
		texts := append([]string{v.Text}, v.Notes...)
		for ordinal, text := range texts {
			var passage int64
			role := "verse"
			if ordinal > 0 {
				role = "note"
			}
			if err := tx.QueryRowContext(ctx, query("quran-passage"), version, fmt.Sprintf("%s:%d", role, ordinal), ordinal, language, text, ingest.Hash([]byte(text))).Scan(&passage); err != nil {
				return errors.Join(err, rows.Close())
			}
			if err := exec("quran-role", passage, role); err != nil {
				return errors.Join(err, rows.Close())
			}
		}
		if v.Header != "" {
			if err := exec("quran-header", release, v.Surah, v.Header, ingest.Hash([]byte(v.Header))); err != nil {
				return errors.Join(err, rows.Close())
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if err := exec("fixture-publish", now, release); err != nil {
		return err
	}
	if err := exec("fixture-activate", release, q.EditionID); err != nil {
		return err
	}
	if err := exec("import-published", release, id); err != nil {
		return err
	}
	if err := exec("admission-insert", release, id, review, run.Synthetic); err != nil {
		return err
	}
	if err := exec("source-publish", current.ID, run.Synthetic); err != nil {
		return err
	}
	if err := exec("quran-link-editions"); err != nil {
		return err
	}
	if err := rebuild(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

// RebuildIndex replaces only eligible projections and both indexes atomically.
func (s *Store) RebuildIndex(ctx context.Context) error {
	if !s.write {
		return ingest.ErrPermission
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rebuild(ctx, tx); err != nil {
		return err
	}
	if err := rebuildDossierIndex(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func rebuild(ctx context.Context, tx *sql.Tx) error {
	for _, name := range []string{"rebuild-alias-save", "rebuild-original-clear", "rebuild-normal-clear", "rebuild-projection-clear"} {
		if _, err := tx.ExecContext(ctx, query(name)); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, query("rebuild-eligible"))
	if err != nil {
		return err
	}
	statements := make([]*sql.Stmt, 0, 3)
	for _, name := range []string{"fixture-projection", "fixture-original-index", "fixture-normal-index"} {
		stmt, err := tx.PrepareContext(ctx, query(name))
		if err != nil {
			for _, s := range statements {
				s.Close()
			}
			return errors.Join(err, rows.Close())
		}
		statements = append(statements, stmt)
	}
	defer func() {
		for _, s := range statements {
			s.Close()
		}
	}()
	for rows.Next() {
		var id int64
		var original, aliases string
		if err := rows.Scan(&id, &original, &aliases); err != nil {
			return errors.Join(err, rows.Close())
		}
		normalized := search.Normalize(original)
		for i, args := range [][]any{{id, normalized, aliases, search.NormalizerVersion}, {id, original}, {id, normalized, aliases}} {
			if _, err := statements[i].ExecContext(ctx, args...); err != nil {
				return errors.Join(err, rows.Close())
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, name := range []string{"rebuild-alias-drop", "generation-advance", "fts-check-original", "fts-check-normalized"} {
		if _, err := tx.ExecContext(ctx, query(name)); err != nil {
			return err
		}
	}
	return nil
}

// SourceCheck returns the operator's recorded current-version check, not a request.
func (s *Store) SourceCheck(ctx context.Context, id string) (string, string, string, error) {
	var version, checked, until string
	err := s.db.QueryRowContext(ctx, query("source-check-read"), id).Scan(&version, &checked, &until)
	return version, checked, until, err
}

// RecordSourceCheck expires visibility on new versions and rebuilds eligible FTS.
func (s *Store) RecordSourceCheck(ctx context.Context, id, version string) error {
	if !s.write || strings.TrimSpace(version) == "" {
		return ingest.ErrPermission
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, query("source-check"), id, version, now.Format(time.RFC3339), now.Add(24*time.Hour).Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM restore_provider_rechecks WHERE source_id=?", id); err != nil {
		return err
	}
	if err := rebuild(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) restoreProviderPending(ctx context.Context, source string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE name='restore_provider_rechecks')").Scan(&exists)
	if err != nil || !exists {
		return false, err
	}
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM restore_provider_rechecks WHERE source_id=?)", source).Scan(&exists)
	return exists, err
}
