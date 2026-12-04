// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/books_test.go

package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/store"
)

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
		{records[1].Path() + "&reading=side-by-side", 200, "No currently permitted Arabic-English alignment"},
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
