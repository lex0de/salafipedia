// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/islamqa_test.go

package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestIslamQAMetadata(t *testing.T) {
	h, _ := hadithSite(t)
	for _, path := range []string{"/fatawa/islamqa", "/fatawa/islamqa/ar", "/fatawa/islamqa/en/49030", "/fatawa/islamqa/xx/49030", "/sources/islamqa-info-links"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 || strings.Contains(w.Body.String(), "https://islamqa.info") {
			t.Fatalf("excluded route %s: %d", path, w.Code)
		}
	}
	for _, query := range []string{"IslamQA English ٤٩٠٣٠", "الإسلام سؤال وجواب ٤٩٠٣٠", "الطهارة"} {
		for _, route := range []string{"/search?availability=external&comparative=1&source=islamqa-info-links&q=", "/evidence?comparative=1&q="} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", route+url.QueryEscape(query), nil))
			if w.Code != 200 || strings.Contains(w.Body.String(), "https://islamqa.info") || strings.Contains(w.Body.String(), "/fatawa/islamqa/") {
				t.Fatalf("excluded metadata %s: %d", route, w.Code)
			}
		}
	}
}
