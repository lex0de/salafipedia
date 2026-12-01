// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/hadith_fixtures.go

package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/hadith"
)

// SeedHadithDevelopment is invoked only by the explicit development CLI command.
// It cannot run in a nonempty production library or authorize a real source.
func (s *Store) SeedHadithDevelopment(ctx context.Context) error {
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
	for _, language := range []string{"ar", "en"} {
		source, body := parser.Development(language, "1", target)
		if _, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), ""); err == nil {
			if language == "ar" {
				reader, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
				if err != nil {
					return err
				}
				target = reader.Document.Version
			}
			continue
		}
		f, err := os.CreateTemp(s.dir, "synthetic-hadith-*.jsonl")
		if err != nil {
			return err
		}
		path := f.Name()
		_, writeErr := f.Write(body)
		err = errors.Join(writeErr, f.Close())
		if err != nil {
			return err
		}
		a, acquireErr := ingest.Acquire(ctx, s.dir, source, filepath.Clean(path), false)
		removeErr := os.Remove(path)
		if err := errors.Join(acquireErr, removeErr); err != nil {
			return err
		}
		run, err := s.StageImport(ctx, registry, source, a, false)
		if err != nil {
			return err
		}
		if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic fixture generator; no scholarly review", true, true, source, registry); err != nil {
			return err
		}
		if err := s.PromoteImport(ctx, run.ID, source, registry); err != nil {
			return err
		}
		if language == "ar" {
			reader, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
			if err != nil {
				return err
			}
			target = reader.Document.Version
		}
	}
	return nil
}
