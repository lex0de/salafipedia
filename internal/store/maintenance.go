// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/maintenance.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/search"
)

// IndexStatus distinguishes physical projection counts from current eligibility.
type IndexStatus struct {
	Eligible, Projected, Missing, Ineligible     int
	OriginalBytes, NormalizedBytes, DossierBytes int64
	DossierProjected                             int
	Normalizer                                   string
	Generation                                   int64
}

const eligibleIndex = `SELECT p.id FROM permitted_passages p JOIN readable_versions v ON v.id=p.version_id
	WHERE v.source_index='allow' AND v.edition_index='allow' AND p.component_index=1
	AND NOT EXISTS(SELECT 1 FROM hadith_components h JOIN rights_grants g ON g.source_id=h.source_id AND g.edition_id IS NULL
	WHERE h.passage_id=p.id AND g."index"<>'allow')`

// IndexStatus returns fresh counts using the same visibility rules as rebuild.
func (s *Store) IndexStatus(ctx context.Context) (IndexStatus, error) {
	out := IndexStatus{Normalizer: search.NormalizerVersion}
	err := s.db.QueryRowContext(ctx, `WITH eligible AS MATERIALIZED (`+eligibleIndex+`) SELECT
	(SELECT count(*) FROM eligible),(SELECT count(*) FROM search_projections),
	(SELECT count(*) FROM eligible e WHERE NOT EXISTS(SELECT 1 FROM search_projections p WHERE p.passage_id=e.id)),
	(SELECT count(*) FROM search_projections p WHERE NOT EXISTS(SELECT 1 FROM eligible e WHERE e.id=p.passage_id)),
	(SELECT count(*) FROM dossier_fts),(SELECT generation FROM library_state WHERE id=1)`).Scan(
		&out.Eligible, &out.Projected, &out.Missing, &out.Ineligible, &out.DossierProjected, &out.Generation)
	if err != nil {
		return out, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT
	coalesce(sum(pgsize) FILTER(WHERE name GLOB 'original_fts_*'),0),
	coalesce(sum(pgsize) FILTER(WHERE name GLOB 'normalized_fts_*'),0),
	coalesce(sum(pgsize) FILTER(WHERE name GLOB 'dossier_fts_*'),0) FROM dbstat`).Scan(
		&out.OriginalBytes, &out.NormalizedBytes, &out.DossierBytes)
	return out, err
}

// VerifyIndex verifies FTS integrity, original fidelity and projection eligibility.
func (s *Store) VerifyIndex(ctx context.Context) (IndexStatus, error) {
	if !s.write {
		return IndexStatus{}, ingest.ErrPermission
	}
	v, err := s.IndexStatus(ctx)
	if err != nil {
		return v, err
	}
	if v.Ineligible != 0 || v.Missing != 0 {
		return v, fmt.Errorf("%w: projection eligibility changed (missing %d, ineligible %d); run index rebuild", ErrIntegrity, v.Missing, v.Ineligible)
	}
	if err := s.verifyProjections(ctx); err != nil {
		return v, err
	}
	for _, q := range []string{"fts-check-original", "fts-check-normalized"} {
		if _, err := s.db.ExecContext(ctx, query(q)); err != nil {
			return v, fmt.Errorf("%w: %s: %v", ErrIntegrity, q, err)
		}
	}
	return v, s.verifyDossiers(ctx)
}

// MaintenanceStatus reports local storage and freshly tested SQLite health.
type MaintenanceStatus struct {
	DataDir, SQLite, Integrity, Recovery, LastVerifiedBackup string
	Schema, PendingMigrations, BackupCount                   int
	DatabaseBytes, WALBytes, ArtifactBytes, BackupBytes      int64
	PageSize, Freelist, PageCount, VacuumSuggestedFreeBytes  int64
	Ledger                                                   LedgerBinding
	LedgerCurrent                                            int
	PendingRetention                                         int
	Index                                                    *IndexStatus
}

// MaintenanceStatus inspects storage and ledger recovery without changing content.
func (s *Store) MaintenanceStatus(ctx context.Context, registry *catalog.Registry) (MaintenanceStatus, error) {
	out := MaintenanceStatus{DataDir: s.dir, Recovery: "unbound; no verified operational lineage"}
	var err error
	out.Schema, err = s.history(ctx)
	if err != nil {
		return out, err
	}
	migrations, err := migrations()
	if err != nil {
		return out, err
	}
	out.PendingMigrations = len(migrations) - out.Schema
	for _, scan := range []struct {
		sql  string
		dest any
	}{{"SELECT sqlite_version()", &out.SQLite}, {"PRAGMA quick_check(1)", &out.Integrity},
		{"PRAGMA page_size", &out.PageSize}, {"PRAGMA page_count", &out.PageCount}, {"PRAGMA freelist_count", &out.Freelist}} {
		if err := s.db.QueryRowContext(ctx, scan.sql).Scan(scan.dest); err != nil {
			return out, err
		}
	}
	for name, target := range map[string]*int64{"library.sqlite": &out.DatabaseBytes, "library.sqlite-wal": &out.WALBytes} {
		if st, err := s.root.Lstat(name); err == nil {
			*target = st.Size()
		} else if !errors.Is(err, os.ErrNotExist) {
			return out, err
		}
	}
	out.ArtifactBytes, err = retainedArtifactBytes(s.root)
	if err != nil {
		return out, err
	}
	out.VacuumSuggestedFreeBytes = 2 * out.DatabaseBytes
	out.Ledger, err = s.ledgerBinding(ctx)
	if err != nil {
		return out, err
	}
	if out.Ledger.Identity != "" {
		if err := s.maintenanceLedgerStatus(ctx, registry, &out); err != nil {
			return out, err
		}
	}
	if out.PendingMigrations == 0 {
		idx, err := s.IndexStatus(ctx)
		if err != nil {
			return out, err
		}
		out.Index = &idx
	}
	return out, nil
}

func retainedArtifactBytes(root *os.Root) (int64, error) {
	info, err := root.Lstat("artifacts/sha256")
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("%w: invalid artifact directory", ErrIntegrity)
	}
	dir, err := root.Open("artifacts/sha256")
	if err != nil {
		return 0, err
	}
	defer dir.Close()
	var size int64
	for {
		items, err := dir.Readdir(128)
		for _, entry := range items {
			if entry.Mode().IsRegular() {
				size += entry.Size()
			}
		}
		if errors.Is(err, os.ErrNotExist) {
			return size, err
		}
		if err != nil || len(items) == 0 {
			return size, ignoreEOF(err)
		}
	}
}

func (s *Store) maintenanceLedgerStatus(ctx context.Context, registry *catalog.Registry, out *MaintenanceStatus) error {
	h := s.ledger
	if h == nil {
		var err error
		h, err = openLedger(ctx, out.Ledger.Path, false)
		if err != nil {
			out.Recovery = err.Error()
			return nil
		}
		defer h.close()
	}
	out.LedgerCurrent, _ = h.data.Head()
	switch {
	case h.data.Identity != out.Ledger.Identity || !h.data.prefix(out.Ledger.Sequence, out.Ledger.Head):
		out.Recovery = "blocked; newer or correct trusted ledger required"
	case out.LedgerCurrent > out.Ledger.Sequence:
		out.Recovery = "pending; apply trusted ledger with maintenance recover"
	default:
		out.Recovery = "in sync"
	}
	backups, err := h.registeredBackups(ctx, registry)
	if err != nil {
		return err
	}
	out.BackupCount = len(backups)
	for _, w := range h.data.Entries {
		if w.Retention != "allow" {
			out.PendingRetention++
		}
	}
	for _, b := range backups {
		if b.Verified > out.LastVerifiedBackup {
			out.LastVerifiedBackup = b.Verified
		}
		out.BackupBytes += b.Bytes
	}
	return nil
}

// Maintain executes explicit stopped-library housekeeping. Vacuum never certifies erasure.
func (s *Store) Maintain(ctx context.Context, action string, registry *catalog.Registry) error {
	if !s.write {
		return ingest.ErrPermission
	}
	switch action {
	case "checkpoint":
		return s.checkpoint(ctx)
	case "optimize":
		if _, err := s.db.ExecContext(ctx, "PRAGMA optimize"); err != nil {
			return err
		}
		return s.checkpoint(ctx)
	case "vacuum":
		var ledger WithdrawalLedger
		if s.ledger != nil {
			ledger = s.ledger.data
		}
		if _, err := s.backupMaterials(ctx, registry, ledger); err != nil {
			return fmt.Errorf("vacuum would reconstruct a temporary copy: %w", err)
		}
		if err := s.Verify(ctx); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, "VACUUM"); err != nil {
			return fmt.Errorf("SQLite vacuum requires free space (plan for twice the database size): %w", err)
		}
		if err := s.checkpoint(ctx); err != nil {
			return err
		}
		return s.Verify(ctx)
	}
	return fmt.Errorf("unknown maintenance action")
}

// Releases lists immutable release identity and publication state.
func (s *Store) Releases(ctx context.Context, edition, release string) ([]BackupRelease, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.source_id,r.edition_id,r.id,rev.upstream_version,r.state,
	(SELECT count(*) FROM document_versions WHERE release_id=r.id),coalesce(e.active_release_id=r.id,0)
	FROM edition_releases r JOIN editions e ON e.id=r.edition_id JOIN source_revisions rev ON rev.id=r.revision_id
	WHERE (?='' OR r.edition_id=?) AND (?='' OR r.id=?) ORDER BY r.edition_id, r.published_at DESC,r.id`, edition, edition, release, release)
	if err != nil {
		return nil, err
	}
	var out []BackupRelease
	for rows.Next() {
		var r BackupRelease
		if err := rows.Scan(&r.Source, &r.Edition, &r.Release, &r.Version, &r.State, &r.Records, &r.Active); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		out = append(out, r)
	}
	return out, errors.Join(rows.Err(), rows.Close())
}

// RollbackRelease activates only a currently permitted, intact reviewed historical release.
func (s *Store) RollbackRelease(ctx context.Context, edition, release, actor, reason string) error {
	if !s.write || s.ledger == nil || !validActor(actor, 160) || !validActor(reason, 2048) {
		return ingest.ErrPermission
	}
	var source, state, active, version string
	var synthetic, provider bool
	var permitted bool
	err := s.db.QueryRowContext(ctx, `SELECT r.source_id,r.state,coalesce(e.active_release_id,''),rev.upstream_version,s.synthetic,
	coalesce(q.requires_current,0),sg.store='allow' AND sg."index"='allow' AND sg.display='allow'
	AND eg.store='allow' AND eg."index"='allow' AND eg.display='allow'
	FROM edition_releases r JOIN editions e ON e.id=r.edition_id JOIN sources s ON s.id=r.source_id
	JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL JOIN rights_grants eg ON eg.edition_id=e.id
	JOIN source_revisions rev ON rev.id=r.revision_id LEFT JOIN quran_edition_conventions q ON q.edition_id=e.id
	WHERE e.id=? AND r.id=? AND s.enabled=1 AND s.status='approved'`, edition, release).Scan(&source, &state, &active, &version, &synthetic, &provider, &permitted)
	if err != nil || state != "published" || !permitted {
		return fmt.Errorf("%w: release is not a currently permitted, published member of the edition", ingest.ErrPermission)
	}
	if provider {
		current, _, until, err := s.SourceCheck(ctx, source)
		if err != nil || current != version || until <= time.Now().UTC().Format(time.RFC3339) {
			return fmt.Errorf("%w: historical release fails the current provider version requirement", ingest.ErrPermission)
		}
	}
	var runID string
	err = s.db.QueryRowContext(ctx, `SELECT ir.id FROM release_admissions a JOIN import_runs ir ON ir.id=a.run_id
		JOIN import_reviews rr ON rr.id=a.review_id WHERE a.release_id=? AND ir.release_id=a.release_id AND rr.run_id=ir.id
		AND rr.report_hash=ir.report_hash AND ir.state='published' AND rr.publication_authorized=1
		AND a.synthetic=? AND ir.synthetic=? AND rr.synthetic=?`, release, synthetic, synthetic, synthetic).Scan(&runID)
	if err != nil {
		return fmt.Errorf("%w: original exact-report approval is unavailable", ingest.ErrPermission)
	}
	run, err := s.ImportRun(ctx, runID)
	if err != nil {
		return err
	}
	if run.Specification.Quran == nil && run.Specification.LocalEdition() == nil {
		return fmt.Errorf("%w: archived release has no supported pinned parser specification", ErrIntegrity)
	}
	if err := s.validateEvidence(ctx, run, run.Specification); err != nil {
		return err
	}
	if err := s.Verify(ctx); err != nil {
		return err
	}
	if release == active {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hasReadable bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permitted_versions WHERE release_id=?)`, release).Scan(&hasReadable); err != nil {
		return err
	}
	if !hasReadable {
		return fmt.Errorf("%w: release has no currently readable original records", ingest.ErrPermission)
	}
	if _, err := tx.ExecContext(ctx, query("fixture-activate"), release, edition); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO release_activations(edition_id,release_id,previous_id,actor,reason,created_at)
	VALUES(?,?,?,?,?,?)`, edition, release, active, actor, reason, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if err := rebuild(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func countScalar(ctx context.Context, db *sql.DB, q string, args ...any) (int, error) {
	var n int
	err := db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}
