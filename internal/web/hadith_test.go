// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/hadith_test.go

package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
	"github.com/lex0de/shiapedia/internal/store"
)

func hadithSite(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	h, s, _ := hadithSiteLibrary(t)
	return h, s
}

func hadithSiteLibrary(t *testing.T) (http.Handler, *store.Store, string) {
	t.Helper()
	ctx := context.Background()
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "library")
	s, err := store.Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := s.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedHadithDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(map[string]string{"data-dir": dir, "base-url": "https://library.example"}, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, cfg, s, r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return h, s, dir
}
func TestHadithHTTP(t *testing.T) {
	h, s := hadithSite(t)
	links, _, err := s.HadithBrowse(context.Background(), "bukhari", "synthetic-hadith-ar", "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	path := reportPath("bukhari", "synthetic-hadith-ar", links[0].ID, links[0].Version)
	for _, tc := range []struct {
		path     string
		status   int
		contains string
	}{
		{"/hadith", 200, "Sahih Muslim"}, {"/hadith/muslim", 200, "No edition is admitted"}, {"/hadith/bukhari", 200, "6 readable reports"},
		{"/hadith/bukhari/synthetic-hadith-ar", 200, "Source table of contents"}, {"/hadith/bukhari/synthetic-hadith-ar/books", 200, "Book 1"},
		{"/hadith/bukhari/synthetic-hadith-ar/books/book-a", 200, "provider 1a"}, {"/hadith/bukhari/synthetic-hadith-ar/books/book-a/chapters/chapter-a", 200, "provider 1b"},
		{"/hadith/bukhari/synthetic-hadith-ar/books/book-a/chapters/chapter-b", 404, "unavailable"},
		{"/hadith/bukhari/synthetic-hadith-ar?after=-1", 400, "Invalid"},
		{path, 200, "SYNTHETIC reviewer A"}, {path + "&mode=english", 200, "SYNTHETIC test translator"}, {path + "&mode=arabic", 200, "نَصٌّ"}, {path + "&print=1", 200, "print-view"},
		{path + "&mode=unknown", 400, "Choose"}, {path + "&version=duplicate", 400, "repeated"},
		{strings.Replace(path, "bukhari", "muslim", 1), 404, "another edition"},
		{"/documents/" + links[0].ID + "/versions/" + links[0].Version, 303, ""},
		{"/search?q=" + url.QueryEscape("Bukhari 1"), 200, "in-book-1"},
		{"/search?q=" + url.QueryEscape("Bukhari [synthetic-hadith-ar;provider] 1a"), 303, ""},
		{"/search?q=" + url.QueryEscape("Muslim -1"), 400, "invalid"},
		{"/search?q=forbiddencanary&corpus=hadith", 200, "No matching admitted"},
		{"/search?q=catalogue&corpus=hadith&language=en&book=book-b", 200, "provider 12/45"},
		{"/search?q=SYNTHETIC&corpus=hadith&grade=sahih", 400, "named grading scholar"},
		{"/search?q=%22%20OR%20*&corpus=hadith", 200, "No matching admitted"},
		{"/search?q=2:255", 303, ""}, {"/quran/112", 200, "Quran"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", tc.path, nil)
			r.Host = "attacker.invalid"
			h.ServeHTTP(w, r)
			body := w.Body.String()
			if w.Code != tc.status || !strings.Contains(body, tc.contains) {
				t.Fatalf("status %d body %s", w.Code, body)
			}
			for _, bad := range []string{"SYNTHETIC PRIVATE forbiddencanary", "<script>alert", "attacker.invalid", "artifacts/sha256"} {
				if strings.Contains(body, bad) {
					t.Fatal("private/unsafe field exposed", bad)
				}
			}
			if w.Header().Get("Content-Security-Policy") == "" {
				t.Fatal("CSP missing")
			}
		})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", reportPath("bukhari", "synthetic-hadith-ar", links[1].ID, links[1].Version), nil))
	if !strings.Contains(w.Body.String(), "&lt;script&gt;") {
		t.Fatal("original hostile text not preserved/escaped")
	}
}

func TestHadithExportRestriction(t *testing.T) {
	ctx := context.Background()
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "private")
	s, err := store.Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	source, body := parser.Development("en", "1", "")
	source.Rights.Permissions["export"] = "deny"
	path := filepath.Join(t.TempDir(), "synthetic.jsonl")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(ctx, dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(ctx, r.Hash, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC reviewer", true, true, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(map[string]string{"data-dir": dir, "base-url": "https://library.example"}, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, cfg, s, r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	links, _, err := s.HadithBrowse(ctx, "bukhari", source.Hadith.EditionID, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	readerPath := reportPath("bukhari", source.Hadith.EditionID, links[0].ID, links[0].Version)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", readerPath, nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "Copy en text") || strings.Contains(w.Body.String(), "Printable reading view") || strings.Contains(w.Body.String(), "Copy grading citation") {
		t.Fatal("restricted copy/print control exposed", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", readerPath+"&print=1", nil))
	if w.Code != 403 {
		t.Fatal("restricted print", w.Code)
	}
}
