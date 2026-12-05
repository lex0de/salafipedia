// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/registry_compatibility.go

package store

import (
	"context"
	"errors"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
)

// Unrelated registry metadata cannot revoke an unchanged exact source approval.
// Changed/removed sources still fail closed and require explicit republication.
func (s *Store) unchangedAdmissions(ctx context.Context, version int, current *catalog.Registry) (map[string]bool, error) {
	result := map[string]bool{}
	if version < 2 {
		return result, nil
	}
	_, _, hash, err := s.State(ctx)
	if err != nil {
		return nil, err
	}
	var raw []byte
	if err := s.db.QueryRowContext(ctx, query("registry-current-snapshot"), hash).Scan(&raw); err != nil {
		return nil, err
	}
	if ingest.Hash(raw) != hash {
		return nil, ingest.ErrIntegrity
	}
	old, err := catalog.Parse(raw)
	if err != nil {
		return nil, err
	}
	unchanged := map[string]bool{}
	for _, a := range old.Sources {
		for _, b := range current.Sources {
			if a.ID == b.ID && mustJSON(a) == mustJSON(b) {
				unchanged[a.ID] = true
			}
		}
	}
	admissions := "release_admissions"
	if version >= 10 {
		admissions = "admitted_imports"
	}
	rows, err := s.db.QueryContext(ctx, `SELECT s.id FROM sources s WHERE s.synthetic=0 AND s.enabled=1 AND s.status='approved' AND EXISTS(SELECT 1 FROM edition_releases r JOIN `+admissions+` a ON a.release_id=r.id WHERE r.source_id=s.id AND r.state='published')`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result[id] = unchanged[id]
	}
	return result, errors.Join(rows.Err(), rows.Close())
}
