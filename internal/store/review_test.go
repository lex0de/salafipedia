// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/review_test.go

package store

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/ingest/books"
)

func TestReviewBindsDisplayedReportAndRights(t *testing.T) {
	ctx := t.Context()
	s, registry, dir := newLibrary(t, true)
	source, raw := books.WritingDevelopment("article", "en", "", 2)
	run, err := s.localBookFixture(ctx, source, raw, registry.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateImport(ctx, run.ID, source, registry.Hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE import_runs SET report=report||' ' WHERE id=?`, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.recordReview(ctx, run, "Invented test reviewer", "Synthetic check"); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("changed displayed report accepted", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE import_runs SET report=? WHERE id=?`, run.Report, run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE rights_grants SET display='deny' WHERE source_id=? AND edition_id IS NULL`, run.SourceID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PreviewImport(ctx, run.ID, "card-1", 1, source, registry.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("preview ignored current denial", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	archive, err := OpenStoppedArchive(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	if err := CloneProduction(ctx, archive, filepath.Join(t.TempDir(), "production"), registry, "test"); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("synthetic archive usable as production", err)
	}
}

func TestIslamQACatalogueWithdrawsWithMetadataDecision(t *testing.T) {
	ctx := t.Context()
	s, registry, _ := newLibrary(t, false)
	ref := catalog.IslamQAReference{}
	first, err := s.IslamQAResults(ctx, ref, "")
	if err != nil || len(first) != 12 {
		t.Fatalf("initial catalogue: %d, %v", len(first), err)
	}
	updated := *registry
	updated.Sources = slices.DeleteFunc(slices.Clone(registry.Sources), func(src catalog.Source) bool { return src.ID == catalog.IslamQALinks })
	raw, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	current, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, current, "test"); err != nil {
		t.Fatal(err)
	}
	links, err := s.IslamQAResults(ctx, ref, "")
	if err != nil || len(links) != 0 {
		t.Fatalf("withdrawn metadata exposed: %v %v", links, err)
	}
}
