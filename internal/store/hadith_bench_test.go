// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/hadith_bench_test.go

package store

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/hadith"
	"github.com/lex0de/salafipedia/internal/search"
)

// largeHadithFixture writes one synthetic record at a time, exceeding 16 MiB.
func largeHadithFixture(t testing.TB) (catalog.Source, string) {
	t.Helper()
	source, small := parser.Development("en", "large-synthetic-1", "")
	scanner := bufio.NewScanner(bytes.NewReader(small))
	scanner.Scan()
	header := append([]byte(nil), scanner.Bytes()...)
	scanner.Scan()
	var record hadith.Record
	if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "large-synthetic.jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	hash, inventory := sha256.New(), sha256.New()
	counter := &countingWriter{w: io.MultiWriter(f, hash)}
	encoder := json.NewEncoder(counter)
	var h hadith.Header
	if err := json.Unmarshal(header, &h); err != nil {
		t.Fatal(err)
	}
	h.Version = source.Hadith.Version
	if err := encoder.Encode(h); err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat("SYNTHETIC catalogue entry for bounded engineering measurements. ", 300)
	for i := 1; i <= 1000; i++ {
		record.ID = fmt.Sprintf("synthetic-record-%06d", i)
		record.Position = i
		record.Numbers = []hadith.Number{{Scheme: "provider", Value: fmt.Sprint(i)}}
		record.Passages = record.Passages[:1]
		record.Passages[0].Text = text + fmt.Sprint(i)
		record.Relations = nil
		fmt.Fprintln(inventory, record.ID)
		if err := encoder.Encode(record); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	source.Hadith.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	source.Hadith.Bytes = counter.n
	source.Hadith.MaxBytes = 64 << 20
	source.Hadith.ExpectedRecords = 1000
	source.Hadith.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	source.Hadith.InventoryEvidence = "SYNTHETIC explicit inventory synthetic-record-000001 through synthetic-record-001000, enumerated in source order"
	return source, path
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	c.n += int64(n)
	return n, err
}

func TestHadithLargeStreamingArtifact(t *testing.T) {
	if testing.Short() {
		t.Skip("large bounded streaming qualification")
	}
	s, r, _ := newLibrary(t, true)
	source, path := largeHadithFixture(t)
	if source.Hadith.Bytes <= 16<<20 {
		t.Fatal("fixture does not exercise source-specific larger limit")
	}
	a, err := ingest.Acquire(context.Background(), s.dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(context.Background(), r.Hash, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	var report HadithReport
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		t.Fatal(err)
	}
	if report.Records != 1000 || report.Diff.Added != 1000 || len(report.Diff.AddedKeys) != 100 {
		t.Fatal("incomplete or unbounded report", report.Records, report.Diff.Added, len(report.Diff.AddedKeys))
	}
}

// BenchmarkSyntheticHadith measures engineering cost, never hadith relevance.
func BenchmarkSyntheticHadith(b *testing.B) {
	ctx := context.Background()
	r, err := catalog.Load("")
	if err != nil {
		b.Fatal(err)
	}
	dir := filepath.Join(b.TempDir(), "library")
	s, err := Open(ctx, dir, true, true)
	if err != nil {
		b.Fatal(err)
	}
	if err := s.Migrate(ctx, r, "benchmark"); err != nil {
		b.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		b.Fatal(err)
	}
	source, path := largeHadithFixture(b)
	start := time.Now()
	a, err := ingest.Acquire(ctx, dir, source, path, false)
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("SYNTHETIC acquisition %s, %d bytes", time.Since(start), a.Bytes)
	start = time.Now()
	run, err := s.StageImport(ctx, r.Hash, source, a, false)
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("SYNTHETIC 1000-record staging %s", time.Since(start))
	start = time.Now()
	publishHadithTest(b, s, r, source, run)
	b.Logf("SYNTHETIC revalidation, review and atomic publication %s", time.Since(start))
	if err := s.Close(); err != nil {
		b.Fatal(err)
	}
	reader, err := Open(ctx, dir, false, false)
	if err != nil {
		b.Fatal(err)
	}
	defer reader.Close()
	info, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		b.Fatal(err)
	}
	var indexBytes int64
	if err := reader.db.QueryRow(`SELECT coalesce(sum(pgsize),0) FROM dbstat WHERE name LIKE '%fts%'`).Scan(&indexBytes); err != nil {
		b.Fatal(err)
	}
	b.Logf("SYNTHETIC database %d bytes; FTS shadow tables %d bytes", info.Size(), indexBytes)
	name, args := hadithBrowseQuery("bukhari", source.Hadith.EditionID, "book-a", "chapter-a", 0)
	plan, err := reader.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query(name), args...)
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
	q, err := search.Compile("catalogue", "normalized")
	if err != nil {
		b.Fatal(err)
	}
	q.Corpus = "hadith"
	b.Run("Search", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := reader.Search(ctx, q, ""); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Collection", func(b *testing.B) {
		for b.Loop() {
			if _, err := reader.HadithEditions(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Chapter", func(b *testing.B) {
		for b.Loop() {
			if _, _, err := reader.HadithBrowse(ctx, "bukhari", source.Hadith.EditionID, "book-a", "chapter-a", 0); err != nil {
				b.Fatal(err)
			}
		}
	})
	id := hadithDocument(source.Hadith.EditionID, "synthetic-record-000001")
	b.Run("Report", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := reader.Hadith(ctx, id, ""); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("ConcurrentReport", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				if _, err := reader.Hadith(ctx, id, ""); err != nil {
					b.Error(err)
				}
			}
		})
	})
}
