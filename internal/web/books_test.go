// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/books_test.go

package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/store"
)

func TestPersianBookReadingAndReviewedPair(t *testing.T) {
	h, s, dir := hadithSiteLibrary(t)
	ctx := t.Context()
	if err := s.SeedBookDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	arabic, _, err := s.ReadBook(ctx, store.BookQuery{Work: "synthetic-workbook", Edition: "synthetic-book-ar"})
	if err != nil || len(arabic) == 0 {
		t.Fatal(err)
	}
	source, raw := parser.Development("fa", arabic[0].Version, 4)
	source.Translators = []string{"SYNTHETIC Persian translator"}
	lines := bytes.Split(raw, []byte("\n"))
	var record hadith.Record
	if err := json.Unmarshal(lines[1], &record); err != nil {
		t.Fatal(err)
	}
	record.Passages[0].Text = "این یک کارت آزمایشی است."
	lines[1], err = json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Join(lines, []byte("\n"))
	source.Book.Bytes, source.Book.SHA256 = int64(len(raw)), ingest.Hash(raw)
	file := filepath.Join(t.TempDir(), "synthetic-persian.jsonl")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	_, _, registry, err := s.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := ingest.Acquire(ctx, dir, source, file, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(ctx, registry, source, artifact, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC review fixture", true, true, source, registry); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, registry); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"persian", "side-by-side"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", arabic[0].Path()+"&reading="+mode, nil))
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, `lang="fa" dir="rtl"`) || !strings.Contains(body, record.Passages[0].Text) {
			t.Fatalf("Persian mode %s: %d", mode, w.Code)
		}
		if mode == "side-by-side" && !strings.Contains(body, "book-parallel-grid") {
			t.Fatal("explicit reviewed Persian correspondence not rendered")
		}
	}
}

func TestScholarlyRoutes(t *testing.T) {
	h, s := hadithSite(t)
	if err := s.SeedBookDevelopment(context.Background()); err != nil {
		t.Fatal(err)
	}
	base := "/books/synthetic-workbook/synthetic-book-ar"
	records, _, err := s.ReadBook(context.Background(), store.BookQuery{Work: "synthetic-workbook", Edition: "synthetic-book-ar"})
	if err != nil || len(records) < 2 {
		t.Fatal("fixture", err)
	}
	for _, tc := range []struct {
		path string
		code int
		want string
	}{
		{"/books", 200, "Al-Aqidah al-Wasitiyyah"},
		{"/scholars?name=taymiyah", 200, "Ibn Taymiyyah"},
		{"/scholars/ibn-taymiyyah", 200, "1263–1328"},
		{"/books/al-aqidah-al-wasitiyyah", 200, "No edition is admitted"},
		{"/books/not-a-work", 404, "Unknown work"},
		{base, 200, "Volume 2"},
		{base + "/volumes/2", 200, "vol. 2"},
		{base + "/sections/blue", 200, "البطاقة الزرقاء"},
		{base + "/pages/1/25?print=1", 200, "&lt;em&gt;preserve literally"},
		{records[0].Path() + "&parallel=1", 200, "SYNTHETIC blue catalogue card"},
		{records[0].Path() + "&reading=side-by-side", 200, "book-parallel-grid"},
		{records[0].Path() + "&reading=english", 200, "SYNTHETIC blue catalogue card"},
		{records[0].Path() + "&reading=arabic", 200, `lang="ar" dir="rtl"`},
		{records[0].Path() + "&reading=side-by-side&print=1", 200, "Scholarly citation"},
		{records[1].Path() + "&reading=side-by-side", 200, "No currently permitted Arabic-translation alignment"},
		{records[1].Path() + "&reading=english", 404, "No currently permitted reviewed passage"},
		{base + "?reading=side-by-side", 400, "Choose a specific passage"},
		{base + "?reading=wrong", 400, "Unknown reading layout"},
		{"/books/al-usul-al-thalathah", 200, "direct translation"},
		{"/artifacts/sha256/619db1644ce242edb597fc73323f83446d47b4fe57e29a7d6db30d0f13466647", 404, ""},
		{"/search?q=Ibn+Taymiyyah", 303, "/scholars/ibn-taymiyyah"},
		{"/search?q=Majmoo+al-Fatawa+3%3A25", 200, "No admitted edition verifies this locator"},
		{"/search?q=SYNTHETIC+catalogue+workbook+1%2F25", 200, "Exact reference choices"},
		{"/search?corpus=book&work=synthetic-workbook&q=blue", 200, "Book body"},
		{"/documents/" + records[0].ID + "/versions/" + records[0].Version, 303, records[0].Path()},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String()+w.Header().Get("Location"), tc.want) || strings.Contains(w.Body.String(), "bookprivatecanary") {
			t.Errorf("%s → %d, want %d and %q", tc.path, w.Code, tc.code, tc.want)
		}
	}
}
