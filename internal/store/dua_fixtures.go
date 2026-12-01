// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dua_fixtures.go

package store

import (
	"context"
	"errors"
	"os"

	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/dua"
)

// SeedDuaDevelopment runs synthetic editions through the regular review workflow.
func (s *Store) SeedDuaDevelopment(ctx context.Context) error {
	dev, _, registry, err := s.State(ctx)
	if err != nil {
		return err
	}
	if !dev {
		if err := s.SeedDevelopment(ctx); err != nil {
			return err
		}
	}
	targets := map[string]string{}
	for _, lang := range []string{"ar", "en", "ar-Latn"} {
		source, body := parser.Development(lang, targets)
		f, err := os.CreateTemp(s.dir, "synthetic-dua-*.jsonl")
		if err != nil {
			return err
		}
		_, writeErr := f.Write(body)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return errors.Join(err, os.Remove(f.Name()))
		}
		a, err := ingest.Acquire(ctx, s.dir, source, f.Name(), false)
		if err := errors.Join(err, os.Remove(f.Name())); err != nil {
			return err
		}
		run, err := s.StageImport(ctx, registry, source, a, false)
		if err != nil {
			return err
		}
		if run.State == "awaiting-review" {
			if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic development generator", true, true, source, registry); err != nil {
				return err
			}
		}
		if err := s.PromoteImport(ctx, run.ID, source, registry); err != nil {
			return err
		}
		if lang == "ar" {
			rows, err := s.db.QueryContext(ctx, `SELECT upstream_id,version_id FROM dua_entries WHERE release_id=?`, "release-"+run.ID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var key, version string
				if err := rows.Scan(&key, &version); err != nil {
					return errors.Join(err, rows.Close())
				}
				targets[key] = version
			}
			if err := errors.Join(rows.Err(), rows.Close()); err != nil {
				return err
			}
		}
	}
	return nil
}
