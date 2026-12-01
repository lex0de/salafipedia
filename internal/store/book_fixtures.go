// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/book_fixtures.go

package store

import (
	"context"
	"errors"
	"os"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/books"
)

func (s *Store) localBookFixture(ctx context.Context, source catalog.Source, raw []byte, reg string) (ImportRun, error) {
	f, err := os.CreateTemp(s.dir, "synthetic-book-*.jsonl")
	if err != nil {
		return ImportRun{}, err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(raw)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return ImportRun{}, err
	}
	artifact, err := ingest.Acquire(ctx, s.dir, source, f.Name(), false)
	if err != nil {
		return ImportRun{}, err
	}
	return s.StageImport(ctx, reg, source, artifact, false)
}

// SeedBookDevelopment uses only invented sources in an isolated development library.
func (s *Store) SeedBookDevelopment(ctx context.Context) error {
	development, _, registry, err := s.State(ctx)
	if err != nil {
		return err
	}
	if !development {
		if err := s.SeedDevelopment(ctx); err != nil {
			return err
		}
	}
	var target string
	for _, lang := range []string{"ar", "en"} {
		source, raw := parser.Development(lang, target, 48)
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
			target = bookDocument(source.Book.EditionID, "card-1") + "-" + run.ID
		}
	}
	return nil
}
