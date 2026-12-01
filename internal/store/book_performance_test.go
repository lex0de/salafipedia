// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/book_performance_test.go

package store

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	parser "github.com/lex0de/salafipedia/internal/ingest/books"
	"github.com/lex0de/salafipedia/internal/search"
)

// TestBookPerformance measures a deliberately larger engineering-only fixture
// when given a new private directory to retain for local inspection.
func TestBookPerformance(t *testing.T) {
	parent := os.Getenv("SALAFIPEDIA_BOOK_BENCH_DIR")
	if parent == "" {
		t.Skip("explicit private benchmark directory required")
	}
	dir := filepath.Join(parent, "large-books")
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("choose a fresh benchmark directory")
	}
	ctx := context.Background()
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, r, "m4a-perf"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	source, raw := parser.Development("en", "", 8000)
	start := time.Now()
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	staging := time.Since(start)
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic performance fixture", true, true, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	start = time.Now()
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	promotion := time.Since(start)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	q, _ := search.Compile("blue", "normalized")
	q.Corpus = "book"
	read := func(i int) error {
		switch i % 3 {
		case 0:
			_, err := s.Search(ctx, q, "")
			return err
		case 1:
			_, _, err := s.ReadBook(ctx, BookQuery{Work: source.Book.CollectionID, Edition: source.Book.EditionID, Section: "blue", After: i})
			return err
		default:
			_, _, err := s.ReadBook(ctx, BookQuery{Work: source.Book.CollectionID, Edition: source.Book.EditionID, Volume: "1", Page: "25", Basis: "print"})
			return err
		}
	}
	for i, name := range []string{"search", "chapter", "print page"} {
		start = time.Now()
		for n := 0; n < 20; n++ {
			if err := read(i); err != nil {
				t.Fatal(err)
			}
		}
		t.Logf("%s mean: %s", name, time.Since(start)/20)
	}
	start = time.Now()
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 12; i++ {
				if err := read(i); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	t.Logf("artifact=%d bytes, stage=%s, promote=%s, concurrent elapsed=%s for 48 mixed reads", len(raw), staging, promotion, time.Since(start))
}
