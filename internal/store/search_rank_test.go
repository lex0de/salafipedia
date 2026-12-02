// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/search_rank_test.go

package store

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/dossiers"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
	"github.com/lex0de/salafipedia/internal/search"
)

func TestRankedSearchTiers(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	for _, c := range []struct {
		term, mode  string
		tier, count int
	}{
		{"quiet reading", "normalized", 1, 1},
		{"quiet, reading", "normalized", 2, 1},
		{"quiet notebook", "normalized", 3, 1},
		{"tawheed", "normalized", 0, 0},
		{"tawheed", "expanded", 4, 1},
		{"مكتبة", "normalized", 2, 2},
		{"مكتبة", "exact", 0, 0},
		{"blue", "normalized", 1, 1},
		{"privatebluebook", "normalized", 0, 0},
	} {
		t.Run(c.term+c.mode, func(t *testing.T) {
			q, err := search.Compile(c.term, c.mode)
			if err != nil {
				t.Fatal(err)
			}
			q.Strict = true
			q.Corpora = []string{"synthetic", "book"}
			page, err := s.Search(ctx, q, "")
			if err != nil || len(page.Documents) != c.count {
				t.Fatalf("matches %d, want %d: %v", len(page.Documents), c.count, err)
			}
			for _, d := range page.Documents {
				if d.MatchTier != c.tier || d.Version == "" || d.CitationID == "" || d.UpstreamVersion == "" {
					t.Fatal(d)
				}
			}
			repeat, err := s.Search(ctx, q, "")
			if err != nil || !slices.EqualFunc(page.Documents, repeat.Documents, func(a, b catalog.Document) bool { return a.ID == b.ID && a.Version == b.Version }) {
				t.Fatal("unstable ranking")
			}
		})
	}
}

func TestRankedCursorExpiresAlongsideProviderGrant(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	ctx := context.Background()
	d := ingesttest.Build(t, "translation", "1")
	d.Source.Quran.RequiresCurrent = true
	run := stageFixture(t, s, r, d, false)
	approveFixture(t, s, r, d, run)
	if err := s.RecordSourceCheck(ctx, d.Source.ID, "1"); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
	q, _ := search.Compile("library index sample", "normalized")
	q.Strict, q.Corpora = true, []string{"quran"}
	first, err := s.Search(ctx, q, "")
	if err != nil || len(first.Documents) != 20 || first.Next == "" {
		t.Fatal(len(first.Documents), err)
	}
	second, err := s.Search(ctx, q, first.Next)
	if err != nil || len(second.Documents) != 20 {
		t.Fatal(len(second.Documents), err)
	}
	for _, d := range second.Documents {
		if slices.ContainsFunc(first.Documents, func(x catalog.Document) bool { return x.Version == d.Version }) {
			t.Fatal("duplicate across pages", d.Version)
		}
	}
	ordinal := 0
	edition := first.Documents[0]
	input := syntheticDossier(dossiers.Target{Citation: edition.CitationID, Version: edition.Version, Ordinal: &ordinal})
	revision, err := s.SaveDossier(ctx, input, false)
	if err != nil {
		t.Fatal(err)
	}
	publishSyntheticDossier(t, s, revision)
	published, err := s.Dossier(ctx, input.Slug, 0, true)
	if err != nil || published.ReviewRequired || !published.CanPrint {
		t.Fatal("current dossier unavailable", err)
	}
	if _, err := s.db.Exec("UPDATE source_checks SET valid_until='2000-01-01T00:00:00Z' WHERE source_id=?", d.Source.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, q, first.Next); !errors.Is(err, ErrCursor) {
		t.Fatal(err)
	}
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) > 0 {
		t.Fatal("expired evidence leaked", err)
	}
	blocked, err := s.Dossier(ctx, input.Slug, revision.Number, true)
	if err != nil || !blocked.ReviewRequired || blocked.CanPrint || blocked.Sections[1][0].Quote != "" {
		t.Fatal("expired dossier quote or export leak", err)
	}
	cards, _, err := s.DossierCatalogue(ctx, DossierFilter{Citation: edition.CitationID})
	if err != nil || len(cards) != 0 {
		t.Fatal("stale dependency link visible in search", err)
	}
	if _, err := s.Citation(ctx, first.Documents[0].CitationID); err == nil {
		t.Fatal("expired citation resolved")
	}
}
