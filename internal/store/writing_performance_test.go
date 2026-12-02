// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/writing_performance_test.go

package store

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest/books"
	"github.com/lex0de/salafipedia/internal/search"
)

// TestWritingPerformance measures representative mixed-corpus engineering fixtures.
func TestWritingPerformance(t *testing.T) {
	parent := os.Getenv("SALAFIPEDIA_WRITING_BENCH_DIR")
	if parent == "" {
		t.Skip("explicit private benchmark directory required")
	}
	dir := filepath.Join(parent, "mixed-writings")
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("choose a fresh private benchmark directory")
	}
	ctx := context.Background()
	registry, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, registry, "m4b-perf"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedWritingDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	bookSource, bookRaw := books.Development("en", "", 8000)
	articleSource, articleRaw := books.WritingDevelopment("article", "en", "", 2000)
	for _, specimen := range []struct {
		source catalog.Source
		raw    []byte
	}{{bookSource, bookRaw}, {articleSource, articleRaw}} {
		start := time.Now()
		run, err := s.localBookFixture(ctx, specimen.source, specimen.raw, registry.Hash)
		if err != nil {
			t.Fatal(err)
		}
		stage := time.Since(start)
		if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic performance fixture", true, true, specimen.source, registry.Hash); err != nil {
			t.Fatal(err)
		}
		start = time.Now()
		if err := s.PromoteImport(ctx, run.ID, specimen.source, registry.Hash); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s artifact=%d bytes, stage=%v, publish=%v", specimen.source.Kind, len(specimen.raw), stage, time.Since(start))
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	db, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	var fts int
	if err := reader.db.QueryRowContext(ctx, `SELECT coalesce(sum(pgsize),0) FROM dbstat WHERE name GLOB 'normalized_fts_*' OR name GLOB 'original_fts_*'`).Scan(&fts); err != nil {
		t.Fatal(err)
	}
	t.Logf("database=%d bytes FTS=%d bytes", db.Size(), fts)

	cards, err := reader.Writings(ctx, WritingFilter{Kind: "fatwa", Language: "en", Number: "C-1"})
	if err != nil || len(cards) != 1 {
		t.Fatal(cards, err)
	}
	fatwa := cards[0]
	cards, err = reader.Writings(ctx, WritingFilter{Kind: "article", Language: "en"})
	if err != nil || len(cards) != 21 {
		t.Fatal(len(cards), err)
	}
	article := cards[0]
	q, err := search.Compile("blue", "normalized")
	if err != nil {
		t.Fatal(err)
	}
	bookQ := q
	bookQ.Corpus = "book"
	checks := []struct {
		name string
		run  func() error
	}{
		{"mixed search", func() error { _, err := reader.Search(ctx, q, ""); return err }},
		{"book search in mixed database", func() error { _, err := reader.Search(ctx, bookQ, ""); return err }},
		{"fatwa reader", func() error {
			_, err := reader.ReadWriting(ctx, fatwa.Kind, fatwa.Source, fatwa.ID, fatwa.Version)
			return err
		}},
		{"article reader", func() error {
			_, err := reader.ReadWriting(ctx, article.Kind, article.Source, article.ID, article.Version)
			return err
		}},
		{"scholar profile data", func() error {
			if _, err := reader.Scholars(ctx); err != nil {
				return err
			}
			_, err := reader.Books(ctx, "", "ibn-taymiyyah")
			return err
		}},
		{"article catalogue", func() error {
			_, err := reader.Writings(ctx, WritingFilter{Kind: "article"})
			return err
		}},
	}
	for _, check := range checks {
		start := time.Now()
		for i := 0; i < 20; i++ {
			if err := check.run(); err != nil {
				t.Fatal(err)
			}
		}
		t.Logf("%s mean=%v", check.name, time.Since(start)/20)
	}
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Go(func() {
			for j := range 12 {
				if err := checks[j%len(checks)].run(); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	t.Logf("48 concurrent mixed reads, 4 workers, elapsed=%v", time.Since(start))
}
