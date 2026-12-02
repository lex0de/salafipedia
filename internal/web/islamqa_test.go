// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/islamqa_test.go

package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestIslamQAMetadata(t *testing.T) {
	h, _ := hadithSite(t)
	for _, tc := range []struct {
		path, contains, forbidden string
		code                      int
	}{
		{"/fatawa/islamqa", "12 verified language records", "What is the meaning of Tawhid?", 200},
		{"/fatawa/islamqa/ar", "5 verified language records", "https://islamqa.info/en/answers/49030", 200},
		{"/fatawa/islamqa/en/49030", "Provider-linked language entry", "Summary of answer", 200},
		{"/fatawa/islamqa/en/12345", "no verified local catalogue entry", "answers/12345", 404},
		{"/fatawa/islamqa/xx/49030", "Catalogue languages", "answers/49030", 404},
		{"/search?availability=external&source=islamqa-info-links&q=" + url.QueryEscape("IslamQA English ٤٩٠٣٠"), "/fatawa/islamqa/en/49030", `/fatawa/islamqa/ar/49030">IslamQA`, 200},
		{"/search?q=" + url.QueryEscape("الإسلام سؤال وجواب ٤٩٠٣٠"), "/fatawa/islamqa/ar/49030", "Summary of answer", 200},
		{"/search?availability=external&source=islamqa-info-links&language=ar&q=" + url.QueryEscape("الطهارة"), "/fatawa/islamqa/ar/11497", "https://islamqa.info/en/search?q=", 200},
		{"/search?availability=local&source=islamqa-info-links&q=tawhid", "No matching admitted text", "/fatawa/islamqa/en/49030", 200},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		body := w.Body.String()
		if w.Code != tc.code || !strings.Contains(body, tc.contains) || strings.Contains(body, tc.forbidden) {
			t.Errorf("%s returned %d, expected %d with %q without %q", tc.path, w.Code, tc.code, tc.contains, tc.forbidden)
		}
	}
}
