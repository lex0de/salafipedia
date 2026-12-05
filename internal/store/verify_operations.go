// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/verify_operations.go

package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/lex0de/shiapedia/internal/ingest"
)

func (s *Store) verifyRetainedEvidence(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id,artifact_hash,artifact_bytes,state,report,report_hash
	FROM import_runs ORDER BY artifact_hash,id`)
	if err != nil {
		return err
	}
	seen := map[string]int64{}
	for rows.Next() {
		var id, hash, state, report, sha string
		var size int64
		if err := rows.Scan(&id, &hash, &size, &state, &report, &sha); err != nil {
			return errors.Join(err, rows.Close())
		}
		if state != "staging" && ingest.Hash([]byte(report)) != sha {
			return errors.Join(fmt.Errorf("%w: retained validation report %s", ErrIntegrity, id), rows.Close())
		}
		if other, ok := seen[hash]; ok && other == size {
			continue
		}
		if !validDigest(hash) || size <= 0 || size > maxArtifactSize {
			return errors.Join(fmt.Errorf("%w: retained import artifact identity %s", ErrIntegrity, id), rows.Close())
		}
		if err := verifyFile(ctx, s.root, "artifacts/sha256/"+hash, BackupFile{hash, size}); err != nil {
			return errors.Join(fmt.Errorf("retained import artifact %s: %w", id, err), rows.Close())
		}
		seen[hash] = size
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	var invalid bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(
	SELECT 1 FROM release_admissions a JOIN import_runs ir ON ir.id=a.run_id
	JOIN edition_releases r ON r.id=a.release_id JOIN import_reviews rev ON rev.id=a.review_id
	WHERE ir.release_id IS NOT a.release_id OR ir.state<>'published' OR ir.edition_id<>r.edition_id OR ir.source_id<>r.source_id
	OR rev.run_id<>ir.id OR rev.report_hash<>ir.report_hash OR rev.publication_authorized<>1 OR rev.synthetic<>ir.synthetic OR a.synthetic<>ir.synthetic
	UNION ALL SELECT 1 FROM import_reviews rr JOIN import_runs ir ON ir.id=rr.run_id WHERE rr.report_hash<>ir.report_hash
	UNION ALL SELECT 1 FROM document_versions v WHERE NOT EXISTS(SELECT 1 FROM citations c WHERE c.version_id=v.id))`).Scan(&invalid)
	if invalid {
		return fmt.Errorf("%w: retained review, release or citation identity does not match", ErrIntegrity)
	}
	if err != nil {
		return err
	}
	version, err := s.history(ctx)
	if err != nil || version < 10 {
		return err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT rv.run_id,rv.report_hash,rv.evidence,rv.evidence_hash,ir.report_hash FROM reference_validations rv JOIN import_runs ir ON ir.id=rv.run_id`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, report, evidence, digest, actual string
		if err := rows.Scan(&id, &report, &evidence, &digest, &actual); err != nil {
			return errors.Join(err, rows.Close())
		}
		if report != actual || ingest.Hash([]byte(evidence)) != digest {
			return errors.Join(ErrIntegrity, rows.Close())
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reference_publications rp JOIN import_runs ir ON ir.id=rp.run_id JOIN edition_releases r ON r.id=rp.release_id WHERE ir.release_id<>r.id OR ir.source_id<>r.source_id OR ir.edition_id<>r.edition_id OR ir.synthetic<>0 OR ir.state<>'published')`).Scan(&invalid)
	if invalid {
		return ErrIntegrity
	}
	return err
}
