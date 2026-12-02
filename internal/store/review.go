// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/review.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// ReviewItem carries queue metadata without loading staged originals.
type ReviewItem struct {
	ID, Source, Edition, Title, Version, State, Parser string
	Records, Surahs, Openings, Notes                   int
	ProviderRequirement                                string
}

// ReviewQueue lists the actual import states without logging original texts.
func (s *Store) ReviewQueue(ctx context.Context, source string, states ...string) ([]ReviewItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ir.id,ir.source_id,edition_id,coalesce(json_extract(specification,'$.title'),ir.source_id),upstream_version,state,parser_version,
	coalesce(json_extract(report,'$.Records'),0),coalesce(json_extract(report,'$.Surahs'),0),coalesce(json_extract(report,'$.Headers'),0),coalesce(json_extract(report,'$.NoteBlocks'),0),
	CASE WHEN json_extract(specification,'$.quran_ingestion.requires_current')=1
	AND (sc.version IS NULL OR sc.version<>ir.upstream_version OR sc.valid_until<=strftime('%Y-%m-%dT%H:%M:%SZ','now'))
	THEN 'Matching provider version check required' ELSE '' END
	FROM import_runs ir LEFT JOIN source_checks sc ON sc.source_id=ir.source_id
	WHERE state<>'staging' AND (?='' OR ir.source_id=?) AND (?='null' OR state IN(SELECT value FROM json_each(?)))
	ORDER BY CASE state WHEN 'approved' THEN 0 WHEN 'awaiting-review' THEN 1 WHEN 'published' THEN 2 ELSE 3 END,created_at DESC,ir.id LIMIT 100`, source, source, mustJSON(states), mustJSON(states))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []ReviewItem
	for rows.Next() {
		var item ReviewItem
		if err := rows.Scan(&item.ID, &item.Source, &item.Edition, &item.Title, &item.Version, &item.State, &item.Parser, &item.Records, &item.Surahs, &item.Openings, &item.Notes, &item.ProviderRequirement); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// PublicationReady verifies the actual approval, permissions, artifact and provider state.
func (s *Store) PublicationReady(ctx context.Context, run ImportRun, source catalog.Source, registry string) error {
	if run.State != "approved" {
		return fmt.Errorf("%w: this run still needs an exact approval", ingest.ErrPermission)
	}
	if !source.Rights.Permissions.Allows("store", "index", "display") {
		return fmt.Errorf("%w: storage, indexing and display grants are required", ingest.ErrPermission)
	}
	var id int64
	if err := s.db.QueryRowContext(ctx, query("import-approved"), run.ID, run.ReportSHA256, run.Synthetic).Scan(&id); err != nil {
		return fmt.Errorf("%w: matching recorded approval required", ingest.ErrPermission)
	}
	if source.Quran != nil && source.Quran.RequiresCurrent {
		version, _, until, err := s.SourceCheck(ctx, source.ID)
		if err != nil || version != source.Quran.Version || until <= time.Now().UTC().Format(time.RFC3339) {
			return fmt.Errorf("%w: matching current provider check required; run sources refresh --source %s --online", ingest.ErrPermission, source.ID)
		}
	}
	var owner, work, kind, language string
	err := s.db.QueryRowContext(ctx, `SELECT e.source_id,e.work_id,w.kind,e.language FROM editions e JOIN works w ON w.id=e.work_id WHERE e.id=?`, run.EditionID).Scan(&owner, &work, &kind, &language)
	if err == nil {
		expectedKind, expectedWork, expectedLanguage := source.Kind, "", ""
		switch {
		case source.Quran != nil:
			expectedKind, expectedWork, expectedLanguage = "quran", "quran-work-"+source.Quran.Role, "ar"
			if source.Quran.Role == "translation" {
				expectedLanguage = "en"
			}
			if source.Quran.Role == "transliteration" {
				expectedLanguage = "ar-Latn"
			}
		case source.LocalEdition() != nil:
			spec := source.LocalEdition()
			expectedWork, expectedLanguage = spec.CollectionID, spec.Language
			switch {
			case source.Writing != nil:
				expectedWork = "writing-work-" + expectedWork
			case source.Book != nil:
			case source.Dua != nil:
				expectedKind, expectedWork = "dua", "dua-work-"+expectedWork
			default:
				expectedKind, expectedWork = "hadith", "hadith-work-"+expectedWork
			}
		}
		if owner != source.ID || work != expectedWork || kind != expectedKind || language != expectedLanguage {
			return fmt.Errorf("%w: incompatible existing edition ownership", ingest.ErrIntegrity)
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return s.validateRun(ctx, run, source, registry)
}

// PreviewPart identifies an authorized original and its role.
type PreviewPart struct{ Role, Language, Text string }

// ReviewPreview holds one explicitly selected staged record.
type ReviewPreview struct {
	Locator, Section string
	Position         int
	Parts            []PreviewPart
}

// PreviewImport opens one private staged record, with current source and component rights.
func (s *Store) PreviewImport(ctx context.Context, id, key string, position int, source catalog.Source, registry string) (ReviewPreview, error) {
	var out ReviewPreview
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.checkImportSource(ctx, source, registry); err != nil {
		return out, err
	}
	if !source.Rights.Permissions.Allows("store", "display") || mustJSON(source) != mustJSON(run.Specification) || run.ReportSHA256 != ingest.Hash([]byte(run.Report)) {
		return out, fmt.Errorf("%w: private preview requires matching source storage and display grants", ingest.ErrPermission)
	}
	var permitted bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(
	SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
	WHERE s.id=? AND s.synthetic=? AND s.status IN('conditional','approved')
	AND g.store='allow' AND g.display='allow'
	AND NOT EXISTS(SELECT 1 FROM editions e LEFT JOIN rights_grants eg ON eg.edition_id=e.id
		WHERE e.id=? AND (e.source_id<>s.id OR eg.id IS NULL OR eg.store<>'allow' OR eg.display<>'allow'))
	)`, source.ID, run.Synthetic, run.EditionID).Scan(&permitted)
	if err != nil {
		return out, err
	}
	if !permitted {
		return out, fmt.Errorf("%w: current source or edition grants block private preview", ingest.ErrPermission)
	}
	if run.State != "awaiting-review" && run.State != "approved" && run.State != "published" {
		return out, fmt.Errorf("%w: preview requires a valid run", ingest.ErrPermission)
	}
	if position < 1 || position > 100000 || len(key) > 160 {
		return out, fmt.Errorf("invalid preview position or record")
	}
	if source.Quran != nil {
		statement := query("stage-read")
		statement = strings.Replace(statement, "ORDER BY surah,ayah", "AND (?='' OR (surah=? AND ayah=?)) ORDER BY surah,ayah LIMIT 1 OFFSET ?", 1)
		var surah, ayah int
		if key != "" {
			left, right, ok := strings.Cut(key, ":")
			surah, _ = strconv.Atoi(left)
			ayah, _ = strconv.Atoi(right)
			if !ok || surah < 1 || surah > 114 || ayah < 1 || ayah > 286 {
				return out, fmt.Errorf("enter a verse as surah:ayah")
			}
			position = 1
		}
		v, _, err := scanStaged(s.db.QueryRowContext(ctx, statement, id, key, surah, ayah, position-1))
		if err != nil {
			return out, err
		}
		if key != "" {
			if err := s.db.QueryRowContext(ctx, `SELECT count(*)+1 FROM staged_quran WHERE run_id=? AND (surah,ayah)<(?,?)`, id, v.Surah, v.Ayah).Scan(&position); err != nil {
				return out, err
			}
		}
		out.Locator, out.Position = v.Key(), position
		lang := "ar"
		switch source.Quran.Role {
		case "translation":
			lang = "en"
		case "transliteration":
			lang = "ar-Latn"
		}
		if v.Header != "" {
			out.Parts = append(out.Parts, PreviewPart{"original opening", lang, v.Header})
		}
		out.Parts = append(out.Parts, PreviewPart{"verse", lang, v.Text})
		for _, note := range v.Notes {
			out.Parts = append(out.Parts, PreviewPart{"original note", lang, note})
		}
		return out, nil
	}
	if key != "" && !catalog.ValidID(key) {
		return out, fmt.Errorf("invalid original record or section ID")
	}
	var raw, hash string
	row := s.db.QueryRowContext(ctx, `SELECT original,sha256 FROM staged_hadith WHERE run_id=? AND
	((?='' AND position=?) OR (?<>'' AND (upstream_id=? OR json_extract(original,'$.chapter')=? OR json_extract(original,'$.book')=?)))
	ORDER BY CASE WHEN upstream_id=? THEN 0 ELSE 1 END,position LIMIT 1`, id, key, position, key, key, key, key, key)
	if err := row.Scan(&raw, &hash); err != nil {
		return out, err
	}
	v, _, err := scanHadith(s.db.QueryRowContext(ctx, `SELECT ?,?`, raw, hash))
	if err != nil {
		return out, err
	}
	out.Locator, out.Section, out.Position = v.ID, v.Chapter, v.Position
	for _, part := range v.Passages {
		// Preview is scoped to the exact edition's source. Composite contributions
		// require an independent review path rather than exposing them here.
		if part.SourceID == source.ID && part.Permissions.Allows("store", "display") {
			out.Parts = append(out.Parts, PreviewPart{part.Role, part.Language, part.Text})
		}
	}
	return out, nil
}

func decodeReport(run ImportRun) (ingest.Report, error) {
	var report ingest.Report
	err := json.Unmarshal([]byte(run.Report), &report)
	return report, err
}

// ActivationImpact compares this staged run with the currently active release.
func (s *Store) ActivationImpact(ctx context.Context, run ImportRun, source catalog.Source) (string, ingest.Diff, error) {
	var release string
	var diff ingest.Diff
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return release, diff, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT coalesce(active_release_id,'') FROM editions WHERE id=?`, run.EditionID).Scan(&release)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return release, diff, err
	}
	report := HadithReport{}
	switch {
	case source.Quran != nil:
		err = s.compareImport(ctx, tx, run.ID, source, &report.Report)
	case source.Book != nil || source.Writing != nil:
		err = compareBook(ctx, tx, run.ID, source, &report)
	case source.Dua != nil:
		err = compareDua(ctx, tx, run.ID, source, &report)
	default:
		err = compareHadith(ctx, tx, run.ID, source, &report)
	}
	if err != nil {
		return release, diff, err
	}
	return release, report.Diff, tx.Commit()
}
