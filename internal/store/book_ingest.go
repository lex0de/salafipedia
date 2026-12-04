// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/book_ingest.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
)

func bookDocument(edition, id string) string {
	return "book-" + edition + "-" + ingest.Hash([]byte(id))[:24]
}

func compareBook(ctx context.Context, tx *sql.Tx, id string, source catalog.Source, report *HadithReport) error {
	edition := source.LocalEdition().EditionID
	table := "book_entries"
	if source.Writing != nil {
		table = "writing_entries"
	}
	var previous string
	err := tx.QueryRowContext(ctx, query("import-active-specification"), edition).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	report.Diff.MetadataChanged = previous != "" && previous != mustJSON(source)
	rows, err := tx.QueryContext(ctx, `SELECT s.upstream_id,b.sha256,s.sha256 FROM staged_hadith s LEFT JOIN editions e ON e.id=? LEFT JOIN `+table+` b ON b.release_id=e.active_release_id AND b.upstream_id=s.upstream_id WHERE s.run_id=? ORDER BY s.position`, edition, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var key, hash string
		var old sql.NullString
		if err := rows.Scan(&key, &old, &hash); err != nil {
			return errors.Join(err, rows.Close())
		}
		switch {
		case !old.Valid:
			report.Diff.Added++
			if len(report.Diff.AddedKeys) < 100 {
				report.Diff.AddedKeys = append(report.Diff.AddedKeys, key)
			}
		case old.String != hash:
			report.Diff.ChangedText++
			if len(report.Diff.ChangedTextKeys) < 100 {
				report.Diff.ChangedTextKeys = append(report.Diff.ChangedTextKeys, key)
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	return tx.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` b JOIN editions e ON e.active_release_id=b.release_id WHERE e.id=? AND NOT EXISTS(SELECT 1 FROM staged_hadith s WHERE s.run_id=? AND s.upstream_id=b.upstream_id)`, edition, id).Scan(&report.Diff.Removed)
}

func insertBookHeader(ctx context.Context, tx *sql.Tx, release string, h hadith.Header) error {
	for i, v := range h.Book.Volumes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO book_volumes VALUES(?,?,?)`, release, v, i+1); err != nil {
			return err
		}
	}
	for _, s := range h.Sections {
		title := s.Arabic
		if h.Language == "en" {
			title = s.English
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO book_sections VALUES(?,?,?,?,?)`, release, s.ID, nullable(s.Parent), s.Position, title); err != nil {
			return err
		}
	}
	return nil
}

func bookLocator(v hadith.Record) string {
	switch v.Location.Basis {
	case "print":
		return "vol. " + v.Location.Volume + ", p. " + v.Location.Page + " · " + v.ID
	case "digital":
		return v.Location.Page + " (digital marker) · " + v.ID
	default:
		return v.Chapter + " · " + v.ID
	}
}

func insertBookReferences(ctx context.Context, tx *sql.Tx, version string, v hadith.Record) error {
	if loc := v.Location.Semantic; loc != nil {
		if err := loc.Validate(); err != nil {
			return err
		}
		var fs, fa, ls, la any
		if loc.Kind == "tafsir" {
			fs, fa, ls, la = loc.FirstSurah, loc.FirstAyah, loc.LastSurah, loc.LastAyah
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO scholarly_locators VALUES(?,?,?,?,?,?,?,?,?,?)`, version, loc.Kind, loc.Locator, fs, fa, ls, la, mustJSON(loc.Occasions), loc.Classification, loc.Evidence); err != nil {
			return err
		}
	}
	for _, r := range v.Location.References {
		var target, external any
		switch r.State {
		case "verified-local":
			var kind string
			if err := tx.QueryRowContext(ctx, `SELECT kind FROM permitted_versions WHERE id=?`, r.Target).Scan(&kind); err != nil || kind != r.Kind {
				return fmt.Errorf("%w: exact reference target is absent or has the wrong corpus", ingest.ErrIntegrity)
			}
			target = r.Target
		case "verified-external":
			external = r.Target
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO passage_relationships SELECT p.id,?,?,?,?,? FROM passages p WHERE p.version_id=? AND p.ordinal=?`, r.Kind, r.State, target, external, r.Evidence, version, r.Ordinal); err != nil {
			return err
		}
	}
	for _, rel := range v.Relations {
		var valid bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM document_versions fromv JOIN editions fe ON fe.id=fromv.edition_id JOIN permitted_versions tov ON tov.id=? WHERE fromv.id=? AND tov.kind='book' AND fe.work_id=tov.work_id AND fe.language<>tov.edition_language)`, rel.TargetVersion, version).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("%w: parallel passage requires a permitted edition of the same work in a different language", ingest.ErrIntegrity)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO passage_relationships SELECT id,'translation','verified-local',?,NULL,? FROM passages WHERE version_id=? AND ordinal=0`, rel.TargetVersion, rel.Evidence, version); err != nil {
			return err
		}
	}
	return nil
}
