// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/withdrawal_inventory.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// WithdrawalImpact inventories dependencies without exposing original text.
type WithdrawalImpact struct {
	Scope                                      Withdrawal
	Editions, Releases                         []BackupRelease
	Artifacts, SharedArtifacts, Temporary      []string
	Backups                                    []BackupRegistration
	DependentDossiers                          []string
	History                                    []Withdrawal
	Published, Versions, Passages, Projections int
	ImportRuns, ImportReviews, Citations       int
	PendingRuns, StagedRows                    int
	ExternalLinks                              int
}

// WithdrawalImpact reports current and historical records in the selected scope.
func (s *Store) WithdrawalImpact(ctx context.Context, registry *catalog.Registry, w Withdrawal) (WithdrawalImpact, error) {
	out := WithdrawalImpact{Scope: w}
	if err := s.checkWithdrawalScope(ctx, w); err != nil {
		return out, err
	}
	const scope = `WITH release_scope AS (
		SELECT r.id,r.edition_id FROM edition_releases r WHERE r.source_id=:source AND :edition IN('',r.edition_id) AND :release IN('',r.id)
	), run_scope AS (
		SELECT ir.id,ir.artifact_hash,ir.state FROM import_runs ir WHERE ir.source_id=:source AND :edition IN('',ir.edition_id)
		AND (:release='' OR :release=ir.release_id)
	), version_scope AS (
		SELECT v.id,v.release_id FROM document_versions v JOIN release_scope r ON r.id=v.release_id
	), passage_scope AS (
		SELECT p.id FROM passages p JOIN version_scope v ON v.id=p.version_id
		UNION SELECT hc.passage_id FROM hadith_components hc WHERE hc.source_id=:source AND :edition=''
	), artifact_scope AS (
		SELECT artifact_hash AS hash FROM run_scope
		UNION SELECT a.sha256 FROM artifacts a JOIN edition_releases r ON r.revision_id=a.revision_id JOIN release_scope sr ON sr.id=r.id
	) `
	args := []any{sql.Named("source", w.Source), sql.Named("edition", w.Edition), sql.Named("release", w.Release)}
	err := s.db.QueryRowContext(ctx, scope+`SELECT
	(SELECT count(*) FROM version_scope v JOIN edition_releases r ON r.id=v.release_id WHERE r.published_at IS NOT NULL),
	(SELECT count(*) FROM version_scope),(SELECT count(*) FROM passage_scope),
	(SELECT count(*) FROM search_projections p JOIN passage_scope s ON s.id=p.passage_id),
	(SELECT count(*) FROM run_scope),(SELECT count(*) FROM import_reviews rr JOIN run_scope r ON r.id=rr.run_id),
	(SELECT count(*) FROM citations c JOIN version_scope v ON v.id=c.version_id),
	(SELECT count(*) FROM run_scope WHERE state IN('staging','awaiting-review','approved','validation-failed')),
	(SELECT count(*) FROM staged_quran q JOIN run_scope r ON r.id=q.run_id)
		+(SELECT count(*) FROM staged_hadith h JOIN run_scope r ON r.id=h.run_id),
	(SELECT count(*) FROM external_resources WHERE source_id=:source AND :edition='')`, args...).Scan(
		&out.Published, &out.Versions, &out.Passages, &out.Projections, &out.ImportRuns, &out.ImportReviews, &out.Citations, &out.PendingRuns, &out.StagedRows, &out.ExternalLinks)
	if err != nil {
		return out, err
	}
	releases, err := s.Releases(ctx, w.Edition, w.Release)
	if err != nil {
		return out, err
	}
	for _, release := range releases {
		if release.Source == w.Source {
			out.Releases = append(out.Releases, release)
		}
	}
	for _, item := range []struct {
		sql string
		to  *[]string
	}{
		{`SELECT hash FROM artifact_scope ORDER BY hash`, &out.Artifacts},
		{`SELECT a.hash FROM artifact_scope a WHERE EXISTS(SELECT 1 FROM import_runs ir WHERE ir.artifact_hash=a.hash AND NOT EXISTS(SELECT 1 FROM run_scope rs WHERE rs.id=ir.id))
		OR EXISTS(SELECT 1 FROM artifacts at JOIN edition_releases r ON r.revision_id=at.revision_id WHERE at.sha256=a.hash
		AND NOT EXISTS(SELECT 1 FROM release_scope rs WHERE rs.id=r.id)) ORDER BY a.hash`, &out.SharedArtifacts},
		{`SELECT DISTINCT d.slug FROM dossier_evidence d
		WHERE EXISTS(SELECT 1 FROM passage_scope p WHERE p.id=d.passage)
		OR EXISTS(SELECT 1 FROM external_resources x WHERE x.id=d.external AND x.source_id=:source AND :edition='') ORDER BY d.slug`, &out.DependentDossiers},
	} {
		outRows, err := s.db.QueryContext(ctx, scope+item.sql, args...)
		if err != nil {
			return out, err
		}
		for outRows.Next() {
			var value string
			if err := outRows.Scan(&value); err != nil {
				return out, errors.Join(err, outRows.Close())
			}
			*item.to = append(*item.to, value)
		}
		if err := errors.Join(outRows.Err(), outRows.Close()); err != nil {
			return out, err
		}
	}
	out.Temporary, err = filepath.Glob(filepath.Join(s.dir, "staging", "*"))
	if err != nil {
		return out, err
	}
	h := s.ledger
	if h == nil {
		var b LedgerBinding
		b, h, err = s.openOperationalLedger(ctx, "", "", false)
		if err != nil {
			return out, err
		}
		if len(h.data.Entries) != b.Sequence {
			defer h.close()
			return out, fmt.Errorf("%w: withdrawal replay is pending; run maintenance recover", ErrIntegrity)
		}
		defer h.close()
	}
	for _, event := range h.data.Entries {
		if event.Source == w.Source && (w.Edition == "" || event.Edition == "" || event.Edition == w.Edition) &&
			(w.Release == "" || event.Release == "" || event.Release == w.Release) {
			out.History = append(out.History, event)
		}
	}
	backups, err := h.registeredBackups(ctx, registry)
	if err != nil {
		return out, err
	}
	for _, b := range backups {
		for _, m := range b.Materials {
			if m.matches(w) {
				out.Backups = append(out.Backups, b)
				break
			}
		}
	}
	return out, nil
}

// CheckImportWithdrawal denies acquisition or private reuse within a withdrawn scope.
func (s *Store) CheckImportWithdrawal(ctx context.Context, src catalog.Source) error {
	var edition string
	if src.Quran != nil {
		edition = src.Quran.EditionID
	} else if local := src.LocalEdition(); local != nil {
		edition = local.EditionID
	}
	hash, _, _ := src.ArtifactPins()
	var blocked bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(
	SELECT 1 FROM withdrawal_entries w WHERE w.source_id=? AND w.edition_id IN('',?) AND w.release_id=''
	UNION ALL SELECT 1 FROM restricted_artifact_hashes WHERE hash=?)`, src.ID, edition, hash).Scan(&blocked)
	if blocked {
		return fmt.Errorf("%w: this source, edition or shared artifact is withdrawn", ingest.ErrPermission)
	}
	return err
}
