// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/evidence_performance_test.go

package store

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/search"
)

// TestEvidenceMeasurements reads an operator-selected private qualification copy.
func TestEvidenceMeasurements(t *testing.T) {
	dir := os.Getenv("SALAFIPEDIA_EVIDENCE_BENCH_DIR")
	if dir == "" {
		t.Skip("configure a private qualification copy")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	s, err := Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CheckRegistry(ctx, r); err != nil {
		t.Fatal(err)
	}
	db, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	var fts int64
	if err := s.db.QueryRowContext(ctx, `SELECT coalesce(sum(pgsize),0) FROM dbstat WHERE name GLOB 'normalized_fts_*' OR name GLOB 'original_fts_*'`).Scan(&fts); err != nil {
		t.Fatal(err)
	}
	t.Logf("database=%d bytes FTS=%d bytes", db.Size(), fts)
	for _, c := range []struct{ name, input, mode string }{
		{"normalized Arabic", "العقيدة", "normalized"},
		{"common Arabic", "الله", "normalized"},
		{"exact English", "the heavens and the earth", "exact"},
		{"expanded spelling", "tawheed", "expanded"},
		{"mixed synthetic", "blue", "normalized"},
	} {
		q, err := search.Compile(c.input, c.mode)
		if err != nil {
			t.Fatal(err)
		}
		q.Strict = true
		runMeasurement(t, c.name, 20, func() error { _, err := s.Search(ctx, q, ""); return err })
		if c.name == "mixed synthetic" {
			stmt, args := rankStatement(q, 0)
			rows, err := s.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+stmt, args...)
			if err != nil {
				t.Fatal(err)
			}
			var operations []string
			for rows.Next() {
				var id, parent, unused int
				var detail string
				if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(detail, "VIRTUAL TABLE") || strings.Contains(detail, "TEMP B-TREE FOR ORDER BY") || strings.Contains(detail, "MATERIALIZE") {
					operations = append(operations, detail)
				}
			}
			if err := rows.Close(); err != nil {
				t.Fatal(err)
			}
			t.Log("selected query-plan operations:", strings.Join(operations, " | "))
		}
	}
	runMeasurement(t, "coverage", 20, func() error { _, err := s.EvidenceAvailability(ctx, r); return err })
}

func runMeasurement(t *testing.T, name string, n int, run func() error) {
	t.Helper()
	if err := run(); err != nil {
		t.Fatal(err)
	}
	samples := make([]time.Duration, n)
	for i := range samples {
		start := time.Now()
		if err := run(); err != nil {
			t.Fatal(err)
		}
		samples[i] = time.Since(start)
	}
	slices.Sort(samples)
	t.Logf("%s n=%d median=%s p95=%s", name, n, samples[n/2], samples[int(math.Ceil(float64(n)*.95))-1])
}
