// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/quran_bench_test.go

package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
	"github.com/lex0de/salafipedia/internal/search"
)

// BenchmarkSyntheticQuran measures engineering overhead, not corpus relevance.
func BenchmarkSyntheticQuran(b *testing.B) {
	ctx := context.Background()
	dir := filepath.Join(b.TempDir(), "library")
	r, err := catalog.Load("")
	if err != nil {
		b.Fatal(err)
	}
	s, err := Open(ctx, dir, true, true)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	if err := s.Migrate(ctx, r, "benchmark"); err != nil {
		b.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		b.Fatal(err)
	}
	d := ingesttest.Build(b, "translation", "1")
	run := stageFixture(b, s, r, d, false)
	approveFixture(b, s, r, d, run)
	if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
		b.Fatal(err)
	}
	if err := s.Close(); err != nil {
		b.Fatal(err)
	}
	reader, err := Open(ctx, dir, false, false)
	if err != nil {
		b.Fatal(err)
	}
	defer reader.Close()
	if file, err := os.Stat(filepath.Join(dir, "library.sqlite")); err == nil {
		b.Logf("SYNTHETIC database bytes: %d", file.Size())
	} else {
		b.Fatal(err)
	}
	var ftsBytes int64
	if err := reader.db.QueryRow("SELECT coalesce(sum(pgsize),0) FROM dbstat WHERE name LIKE '%fts%'").Scan(&ftsBytes); err == nil {
		b.Logf("SYNTHETIC FTS shadow-table bytes: %d", ftsBytes)
	} else {
		b.Logf("FTS page measurement unavailable: %v", err)
	}
	plan, err := reader.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query("quran-read"), 2, 255, 255, d.Source.Quran.EditionID, "release-"+run.ID)
	if err != nil {
		b.Fatal(err)
	}
	for plan.Next() {
		var id, parent, unused int
		var detail string
		if err := plan.Scan(&id, &parent, &unused, &detail); err != nil {
			b.Fatal(err)
		}
		b.Log(detail)
	}
	if err := plan.Err(); err != nil {
		b.Fatal(err)
	}
	if err := plan.Close(); err != nil {
		b.Fatal(err)
	}
	for _, item := range []struct {
		name               string
		surah, first, last int
	}{{"Verse", 2, 255, 255}, {"ShortSurah", 112, 1, 4}, {"LongSurah", 2, 1, 286}} {
		b.Run(item.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := reader.QuranRead(ctx, item.surah, item.first, item.last, d.Source.Quran.EditionID, "release-"+run.ID); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	q, err := search.Compile("library index", "normalized")
	if err != nil {
		b.Fatal(err)
	}
	q.Corpus, q.Edition = "quran", d.Source.Quran.EditionID
	b.Run("Search", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := reader.Search(ctx, q, ""); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("ConcurrentVerse", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				if _, err := reader.QuranRead(ctx, 2, 255, 255, d.Source.Quran.EditionID, "release-"+run.ID); err != nil {
					b.Error(err)
				}
			}
		})
	})
}
