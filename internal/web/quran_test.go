// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/quran_test.go

package web

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/ingesttest"
	"github.com/lex0de/shiapedia/internal/store"
)

func TestQuranHTTPReadersAndRights(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "library")
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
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
	releases := map[string]string{}
	for _, role := range []string{"arabic", "translation", "transliteration"} {
		d := ingesttest.Build(t, role, "1")
		if role == "translation" {
			d.Source.Rights.Permissions["export"] = "deny"
		}
		a, err := ingest.Acquire(ctx, dir, d.Source, d.Write(t), false)
		if err != nil {
			t.Fatal(err)
		}
		run, err := s.StageImport(ctx, r.Hash, d.Source, a, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC TEST REVIEWER", true, true, d.Source, r.Hash); err != nil {
			t.Fatal(err)
		}
		if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
			t.Fatal(err)
		}
		releases[role] = "release-" + run.ID
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := store.Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	// SQLite's Go implementation is heavily instrumented under -race. This test
	// exercises complete synthetic editions; timeout behavior has separate tests.
	cfg, err := config.Load(map[string]string{"data-dir": dir, "base-url": "https://library.example", "timeout": "30s"}, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, cfg, reader, r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	http.DefaultTransport = blockedTransport{}
	defer func() { http.DefaultTransport = previous }()
	for _, tc := range []struct {
		path     string
		status   int
		contains string
	}{
		{"/quran", 200, "114"}, {"/quran?q=" + url.QueryEscape("البقرة"), 200, "Al-Baqara"},
		{"/quran/2/1?mode=all", 200, "archivenote"}, {"/quran/112?mode=ar", 200, "SYNTHETIC"},
		{"/quran/2/3?mode=ar", 200, "&lt;script&gt;"}, {"/quran/2/1?mode=ar-tr", 200, "tawḥīd"},
		{"/quran/2/1?mode=en&print=1", 403, "not permitted"},
		{"/quran/112?mode=ar&print=1", 200, "print-view"},
		{"/quran/112?from=1&to=4", 200, "112:4"},
		{"/quran/112/4", 200, "/quran/113/1"},
		{"/quran/1/1", 200, "/quran/1/2"},
		{"/quran/115", 404, "Surah"}, {"/quran/2/287", 404, "Ayah"},
		{"/quran/112?from=4&to=1", 400, "range"}, {"/quran/2?mode=fuzzy", 400, "mode"},
		{"/quran/2?mode=ar&mode=en", 400, "repeat"},
		{"/quran/2/1?edition=missing&release=missing", 404, "unavailable"},
		{"/quran/2/1?edition=synthetic-quran-arabic&release=" + releases["translation"], 404, "unavailable"},
		{"/search?q=" + url.QueryEscape("نص تجريبي") + "&corpus=quran&edition=synthetic-quran-arabic", 200, "Verse/text"},
		{"/search?q=archivenote&corpus=quran", 200, "Explanatory note"},
		{"/search?q=tawhid&edition=synthetic-quran-transliteration", 200, "tawḥīd"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			res := httptest.NewRecorder()
			req := httptest.NewRequest("GET", tc.path, nil)
			req.Host = "attacker.invalid"
			h.ServeHTTP(res, req)
			body := res.Body.String()
			if res.Code != tc.status || !strings.Contains(body, tc.contains) {
				t.Fatalf("status=%d expected=%d missing=%q; body tail: %s", res.Code, tc.status, tc.contains, body[max(0, len(body)-500):])
			}
			if strings.Contains(body, "<script>alert") || strings.Contains(body, "attacker.invalid") {
				t.Fatal("unescaped text/host")
			}
		})
	}
	printed := httptest.NewRecorder()
	h.ServeHTTP(printed, httptest.NewRequest("GET", "/quran/112?mode=ar&print=1", nil))
	if printed.Code != 200 || strings.Count(printed.Body.String(), "<dt>Notices</dt>") != 1 || strings.Count(printed.Body.String(), "<dt>Document / version</dt>") != 4 || strings.Count(printed.Body.String(), "<dt>Source</dt>") != 4 {
		t.Fatal("print must preserve each verse citation and original URL while printing identical edition notices once")
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/quran/2/1?mode=en", nil))
	if strings.Contains(res.Body.String(), `id="copy-translation"`) || strings.Contains(res.Body.String(), ">Printable view<") {
		t.Fatal("restricted export controls")
	}
	for _, query := range []string{"2:255", "٢:٢٥٥", "۲:۲۵۵", "Qur'an 2:255", "Al Baqarah 255", "البقرة 255", "112:1-4", "112"} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest("GET", "/search?q="+url.QueryEscape(query), nil))
		if res.Code != 303 || !strings.HasPrefix(res.Header().Get("Location"), "/quran/") {
			t.Fatal("reference", query, res.Code)
		}
	}
	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/documents/quran-synthetic-quran-arabic-002-003", nil))
	if res.Code != 303 || !strings.Contains(res.Header().Get("Location"), url.QueryEscape(releases["arabic"])) {
		t.Fatal("document citation resolution", res.Code)
	}
	res = httptest.NewRecorder()
	path := fmt.Sprintf("/quran/112/1?edition=synthetic-quran-arabic&release=%s&end=4", releases["arabic"])
	h.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
	if res.Code != 200 || !strings.Contains(res.Body.String(), "end=4") || !strings.Contains(res.Body.String(), "https://library.example/quran/") {
		t.Fatal("version-aware citation/range")
	}
}
