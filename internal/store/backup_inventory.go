// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/backup_inventory.go

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

const (
	maxDatabaseSize = 64 << 30
	maxArtifactSize = 512 << 20
	maxBackupMeta   = 32 << 20
)

// BackupFile describes one exact file in a snapshot.
type BackupFile struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// BackupMaterial indicates source, edition, release and optional artifact ownership.
type BackupMaterial struct {
	Source, Edition, Release, SHA256 string
	Synthetic, MetadataOnly          bool
}

// BackupRelease distinguishes historically published releases from the active one.
type BackupRelease struct {
	Source, Edition, Release, Version, State string
	Records                                  int
	Active                                   bool
}

// BackupRun records exact import provenance without including parsed text.
type BackupRun struct {
	ID, Source, Edition, State, ReportSHA256 string
}

// BackupInventory describes the persisted records in the snapshot.
type BackupInventory struct {
	Development bool
	Registry    string
	Schema      []string
	Artifacts   []BackupFile
	Materials   []BackupMaterial
	Releases    []BackupRelease
	Runs        []BackupRun
	Reviews     int
	Dossiers    int
	Published   int
}

func (s *Store) backupMaterials(ctx context.Context, registry *catalog.Registry, ledger WithdrawalLedger) (BackupInventory, error) {
	var out BackupInventory
	version, err := s.history(ctx)
	if err != nil || version == 0 {
		return out, errors.Join(fmt.Errorf("database must have an installed schema"), err)
	}
	sequence, err := migrations()
	if err != nil {
		return out, err
	}
	for _, migration := range sequence[:version] {
		out.Schema = append(out.Schema, ingest.Hash([]byte(migration)))
	}
	out.Development, _, out.Registry, err = s.State(ctx)
	if err != nil {
		return out, err
	}
	// Include staged and failed runs, historical versions, and independent hadith sources.
	sqlText := `SELECT e.source_id,e.id,r.id,'',0,
	coalesce(sg.store,'unknown'),coalesce(eg.store,'unknown'),s.synthetic,0
	FROM edition_releases r JOIN editions e ON e.id=r.edition_id JOIN sources s ON s.id=e.source_id
	LEFT JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL LEFT JOIN rights_grants eg ON eg.edition_id=e.id
	WHERE EXISTS(SELECT 1 FROM document_versions v WHERE v.release_id=r.id)`
	if version >= 2 {
		sqlText += ` UNION SELECT ir.source_id,ir.edition_id,coalesce(ir.release_id,''),ir.artifact_hash,ir.artifact_bytes,
			coalesce(sg.store,'unknown'),CASE WHEN e.id IS NULL THEN 'allow' ELSE coalesce(eg.store,'unknown') END,s.synthetic,0
		FROM import_runs ir JOIN sources s ON s.id=ir.source_id LEFT JOIN editions e ON e.id=ir.edition_id
		LEFT JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL LEFT JOIN rights_grants eg ON eg.edition_id=e.id`
	}
	sqlText += ` UNION SELECT r.source_id,e.id,r.id,a.sha256,CASE WHEN a.locator LIKE 'embedded:%' THEN 0 ELSE a.bytes END,
		coalesce(sg.store,'unknown'),coalesce(eg.store,'unknown'),s.synthetic,0
	FROM artifacts a JOIN edition_releases r ON r.revision_id=a.revision_id JOIN editions e ON e.id=r.edition_id JOIN sources s ON s.id=e.source_id
	LEFT JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL LEFT JOIN rights_grants eg ON eg.edition_id=e.id`
	if version >= 3 {
		sqlText += ` UNION SELECT hc.source_id,v.edition_id,v.release_id,'',0,coalesce(sg.store,'unknown'),hc.store,s.synthetic,0
		FROM hadith_components hc JOIN passages p ON p.id=hc.passage_id JOIN document_versions v ON v.id=p.version_id
		JOIN sources s ON s.id=hc.source_id LEFT JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL`
	}
	if version >= 6 {
		sqlText += ` UNION SELECT x.source_id,'','','',0,'allow','allow',s.synthetic,1
		FROM external_resources x JOIN sources s ON s.id=x.source_id`
	}
	rows, err := s.db.QueryContext(ctx, sqlText+" ORDER BY 1,2,3,4")
	if err != nil {
		return out, err
	}
	grants := map[string]bool{}
	for _, source := range registry.Sources {
		grants[source.ID] = source.Rights.Permissions.Allows("store")
	}
	files := map[string]int64{}
	for rows.Next() {
		var m BackupMaterial
		var size int64
		var sourceGrant, editionGrant string
		if err := rows.Scan(&m.Source, &m.Edition, &m.Release, &m.SHA256, &size, &sourceGrant, &editionGrant, &m.Synthetic, &m.MetadataOnly); err != nil {
			return out, errors.Join(err, rows.Close())
		}
		if sourceGrant != "allow" || editionGrant != "allow" || (!m.Synthetic && !m.MetadataOnly && !grants[m.Source]) {
			return out, errors.Join(fmt.Errorf("%w: complete backup would copy source %s edition %s without affirmative storage permission", ingest.ErrPermission, m.Source, m.Edition), rows.Close())
		}
		if size != 0 {
			prior, found := files[m.SHA256]
			if !validDigest(m.SHA256) || size <= 0 || size > maxArtifactSize || (found && prior != size) {
				return out, errors.Join(fmt.Errorf("%w: invalid artifact ownership or size", ErrIntegrity), rows.Close())
			}
			files[m.SHA256] = size
		}
		if len(out.Materials) == 0 || out.Materials[len(out.Materials)-1] != m {
			out.Materials = append(out.Materials, m)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return out, err
	}
	for _, m := range out.Materials {
		for _, w := range ledger.Entries {
			if m.matches(w) && w.Retention != "allow" {
				return out, fmt.Errorf("%w: withdrawal %d does not allow another copy of %s", ingest.ErrPermission, w.Sequence, m.Source)
			}
		}
	}
	// Persisted non-storable components cannot safely be included in a full database copy.
	for _, table := range retainedComponentTables[:max(0, min(version-3, len(retainedComponentTables)))] {
		var invalid bool
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE store<>'allow')").Scan(&invalid); err != nil {
			return out, err
		}
		if invalid {
			return out, fmt.Errorf("%w: complete backup would include non-storable components in %s", ingest.ErrPermission, table)
		}
	}
	for hash, bytes := range files {
		out.Artifacts = append(out.Artifacts, BackupFile{hash, bytes})
	}
	slices.SortFunc(out.Artifacts, func(a, b BackupFile) int {
		if a.SHA256 < b.SHA256 {
			return -1
		}
		if a.SHA256 > b.SHA256 {
			return 1
		}
		return 0
	})
	return out, s.fillBackupInventory(ctx, version, &out)
}

var retainedComponentTables = [...]string{"dua_components", "book_components", "writing_components"}

func (m BackupMaterial) matches(w Withdrawal) bool {
	return m.Source == w.Source && (w.Edition == "" || w.Edition == m.Edition) && (w.Release == "" || w.Release == m.Release)
}

func (s *Store) fillBackupInventory(ctx context.Context, version int, out *BackupInventory) error {
	rows, err := s.db.QueryContext(ctx, `SELECT r.source_id,r.edition_id,r.id,rev.upstream_version,r.state,
	(SELECT count(*) FROM document_versions v WHERE v.release_id=r.id), coalesce(e.active_release_id=r.id,0)
	FROM edition_releases r JOIN editions e ON e.id=r.edition_id JOIN source_revisions rev ON rev.id=r.revision_id ORDER BY r.edition_id,r.id`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var r BackupRelease
		if err := rows.Scan(&r.Source, &r.Edition, &r.Release, &r.Version, &r.State, &r.Records, &r.Active); err != nil {
			return errors.Join(err, rows.Close())
		}
		out.Releases = append(out.Releases, r)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if version >= 2 {
		rows, err = s.db.QueryContext(ctx, "SELECT id,source_id,edition_id,state,report_hash FROM import_runs ORDER BY id")
		if err != nil {
			return err
		}
		for rows.Next() {
			var r BackupRun
			if err := rows.Scan(&r.ID, &r.Source, &r.Edition, &r.State, &r.ReportSHA256); err != nil {
				return errors.Join(err, rows.Close())
			}
			out.Runs = append(out.Runs, r)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		if err := s.db.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM import_reviews)+(SELECT count(*) FROM editorial_reviews)").Scan(&out.Reviews); err != nil {
			return err
		}
	}
	if version >= 7 {
		var dossierReviews int
		if err := s.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM dossiers),(SELECT count(*) FROM dossier_current),
		(SELECT count(*) FROM dossier_reviews)`).Scan(&out.Dossiers, &out.Published, &dossierReviews); err != nil {
			return err
		}
		out.Reviews += dossierReviews
	}
	return nil
}
