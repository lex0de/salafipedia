// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/writing_fixtures.go

package store

import (
	"context"

	"github.com/lex0de/salafipedia/internal/ingest/books"
)

// SeedWritingDevelopment imports invented catalogue maintenance records in a development library.
func (s *Store) SeedWritingDevelopment(ctx context.Context) error {
	development, _, registry, err := s.State(ctx)
	if err != nil {
		return err
	}
	if !development {
		if err := s.SeedDevelopment(ctx); err != nil {
			return err
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO agents VALUES('synthetic-review-board','SYNTHETIC review board',1) ON CONFLICT DO NOTHING;
	INSERT INTO institutions VALUES('synthetic-review-board','committee','','','Synthetic test identity') ON CONFLICT DO NOTHING;`); err != nil {
		return err
	}
	for _, kind := range []string{"fatwa", "article"} {
		target := ""
		for _, lang := range []string{"ar", "en"} {
			source, raw := books.WritingDevelopment(kind, lang, target, 4)
			run, err := s.localBookFixture(ctx, source, raw, registry)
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
				target = writingDocument(source.Writing.EditionID, "card-1") + "-" + run.ID
			}
		}
	}
	return nil
}
