// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/writing_test.go

package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/store"
)

func TestContemporaryRoutes(t *testing.T) {
	h, data := hadithSite(t)
	ctx := context.Background()
	if err := data.SeedWritingDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	cards, err := data.Writings(ctx, store.WritingFilter{Kind: "fatwa", Language: "en", Number: "C-1"})
	if err != nil || len(cards) != 1 {
		t.Fatal(cards, err)
	}
	printable := cards[0].Path()
	cards, err = data.Writings(ctx, store.WritingFilter{Kind: "fatwa", Language: "en", Number: "C-3"})
	if err != nil || len(cards) != 1 {
		t.Fatal(cards, err)
	}
	restricted := cards[0].Path()
	for _, test := range []struct {
		path, contains, forbidden string
		status                    int
	}{
		{"/fatawa", "SYNTHETIC catalogue maintenance fatwa", "Ibn Baz", 200},
		{"/fatawa/institutions/permanent-committee", "", "External resources", 404},
		{"/fatawa/topics/salah", "No admitted local", "", 200},
		{"/fatawa?availability=external", "No external resources match", "SYNTHETIC catalogue maintenance fatwa", 200},
		{"/fatawa?language=invalid", "Invalid catalogue filters", "", 400},
		{"/fatawa/unknown", "Unknown contemporary", "", 404},
		{"/articles", "transcript", "", 200},
		{"/scholars/ibn-baz/fatawa", "", "Ibn Baz", 404},
		{"/scholars/mustafa-al-adawi/articles", "", "IslamHouse catalogue", 404},
		{"/search?q=فتوى+رقم+C-١", "Exact fatwa reference", "", 200},
		{"/search?q=Fatwa+C-1&edition=synthetic-writing-fatwa-en", printable, "", 303},
		{"/search?q=sorting+drawer&corpus=fatwa&field=question", "Writing question", "", 200},
		{"/search?q=sorting+drawer&corpus=fatwa&field=answer", "No matching admitted text", "Writing question", 200},
		{"/search?q=Ibn+Baz&corpus=fatwa", "No matching admitted text", "Writing answer", 200},
		{printable, "Original question", "<script>alert(1)</script>", 200},
		{printable, "signatory", "writingprivatecanary", 200},
		{printable + "&print=1", "&lt;script&gt;alert(1)&lt;/script&gt;", "writingprivatecanary", 200},
		{restricted, "The original question is unavailable", "Copy this quotation", 200},
		{restricted + "&print=1", "unavailable for printing", "catalogue tray", 403},
	} {
		t.Run(test.path+test.contains, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", test.path, nil))
			response := w.Body.String() + w.Header().Get("Location")
			if w.Code != test.status || !strings.Contains(response, test.contains) || test.forbidden != "" && strings.Contains(response, test.forbidden) {
				t.Fatalf("status %d, expected %d and %q; forbidden %q", w.Code, test.status, test.contains, test.forbidden)
			}
		})
	}
}
