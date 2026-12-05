// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/evidence_test.go

package web

import (
	"context"
	"github.com/lex0de/shiapedia/internal/store"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestEvidenceResearchRoutes(t *testing.T) {
	handler, _, _, _ := testSite(t, true)
	for _, c := range []struct {
		path, query, filters, want, deny string
		status                           int
	}{
		{"/evidence", "", "", "Search coverage", "", 200},
		{"/evidence", "مكتبة", "corpus=synthetic", "<mark>مَكْتَبَةٌ</mark>", "BODY_SENTINEL", 200},
		{"/evidence", "quiet reading room", "mode=exact", "Exact original phrase", "", 200},
		{"/evidence", "quiet  reading room", "mode=exact", "No available matches", "<mark>", 200},
		{"/evidence", "script", "availability=local", "&lt;", "<script>alert", 200},
		{"/evidence", "privatebluebook", "", "No available matches", "BODY_SENTINEL", 200},
		{"/evidence", "tawheed", "mode=expanded", "Curated alias", "", 200},
		{"/evidence", "IslamQA 49030", "", "No verified, currently available reference", "islamqa.info", 200},
		{"/evidence", "الإسلام سؤال وجواب ۴۹۰۳۰", "availability=external&language=ar", "No verified, currently available reference", "islamqa.info", 200},
		{"/evidence", "IslamQA 49030", "availability=local", "No verified, currently available reference", "Provider-linked language entry", 200},
		{"/evidence", "Muslim 1907a", "", "No verified, currently available reference", "No available matches", 200},
		{"/evidence", "Majmu al-Fatawa 3/25", "", "No available matches", "<blockquote", 200},
		{"/evidence", "Ibn Taymiyyah", "", "No available matches", "/scholars/ibn-taymiyyah", 200},
		{"/evidence", "۲:۲۵۵", "", "No verified, currently available reference", "<blockquote", 200},
		{"/evidence", "quiet", "corpus=synthetic&corpus=book", "Local evidence", "", 200},
		{"/evidence", "quiet", "cursor=forged", "stale page cursor", "<blockquote", 400},
		{"/evidence", "quiet", "q=duplicate", "repeat only", "<blockquote", 400},
		{"/evidence", strings.Repeat("1", 257), "", "invalid query length", "<blockquote", 400},
		{"/topics", "", "", "/topics/hadith-sciences", "", 200},
		{"/topics/aqidah", "", "", "External resources", "<blockquote", 200},
		{"/topics/unknown", "", "", "unavailable", "<blockquote", 404},
	} {
		t.Run(c.path+" "+c.query+" "+c.filters, func(t *testing.T) {
			target := c.path + "?q=" + url.QueryEscape(c.query)
			if c.filters != "" {
				target += "&" + c.filters
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
			body := w.Body.String()
			if w.Code != c.status || !strings.Contains(body, c.want) || c.deny != "" && strings.Contains(body, c.deny) {
				t.Fatalf("would like status %d and %q without %q, got status %d", c.status, c.want, c.deny, w.Code)
			}
			if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Fatal("missing restrictive research headers")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/evidence?q=quiet", nil).WithContext(ctx))
	if w.Code != 503 {
		t.Fatal("cancelled request status", w.Code)
	}
}

func TestEvidenceMixedCorporaAndContext(t *testing.T) {
	h, s := hadithSite(t)
	ctx := context.Background()
	for _, seed := range []func(context.Context) error{s.SeedBookDevelopment, s.SeedWritingDevelopment, s.SeedDuaDevelopment} {
		if err := seed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		query, filters string
		want, deny     []string
	}{
		{"blue", "corpus=book&corpus=article&corpus=fatwa&language=en", []string{"Books ·", "Articles and lessons ·", "Fatawa ·", "Full source context"}, []string{"writingprivatecanary", "bookprivatecanary"}},
		{"sorting drawer", "corpus=fatwa&field=question", []string{"question · fatwa", "Permanent reference", "Copy bibliographic citation"}, []string{"writingprivatecanary"}},
		{"Sahih al-Bukhari 1a", "corpus=hadith", []string{"provider 1a", "in-book-1 1a"}, []string{"forbiddencanary"}},
		{"index record", "corpus=hadith&scholar=SYNTHETIC+reviewer+A", []string{"SYNTHETIC reviewer A", "SYNTHETIC assessment A", "Grading scholar"}, []string{"forbiddencanary"}},
		{"bitaqah", "corpus=dua&language=ar-Latn", []string{"transliteration", "<mark>Biṭāqah</mark>"}, []string{"duaprivatecanary"}},
		{"Hisn al-Muslim 1", "corpus=dua", []string{"card 1", "synthetic-dua-latin"}, []string{"duaprivatecanary"}},
		{"Fatwa C-1", "source=synthetic-writing-fatwa-en", []string{"/fatawa/synthetic-writing-fatwa-en/", "C-1"}, []string{"<blockquote"}},
		{"forbiddencanary", "corpus=hadith", []string{"No available matches"}, []string{"<blockquote"}},
	} {
		t.Run(c.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/evidence?q="+url.QueryEscape(c.query)+"&"+c.filters, nil))
			if w.Code != 200 {
				t.Fatalf("status %d", w.Code)
			}
			for _, text := range c.want {
				if !strings.Contains(w.Body.String(), text) {
					t.Errorf("missing %q", text)
				}
			}
			for _, text := range c.deny {
				if strings.Contains(w.Body.String(), text) {
					t.Errorf("exposed %q", text)
				}
			}
		})
	}
	records, err := s.Writings(ctx, store.WritingFilter{Kind: "fatwa", Language: "en", Number: "C-3"})
	if err != nil || len(records) != 1 {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", records[0].Path()+"&print=1", nil))
	if w.Code != 403 || strings.Contains(w.Body.String(), "catalogue tray") {
		t.Fatal("restricted context print", w.Code)
	}
}

func BenchmarkEvidenceFacets(b *testing.B) {
	cards := make([]evidenceCard, 20)
	for i := range cards {
		d := &cards[i].Document
		d.Kind, d.Language, d.MatchTier = "book", "ar", 2
		d.EditionID, d.Edition, d.WorkID, d.Work, d.SourceID = "synthetic-edition", "Synthetic edition", "synthetic-work", "Synthetic work", "synthetic-source"
		d.Classifications, d.AuthorIDs, d.Author = "aqidah|editorial", "synthetic-author", "Synthetic author"
	}
	values := url.Values{"q": {"العقيدة"}, "corpus": {"book", "hadith"}}
	for b.Loop() {
		_ = evidenceFacets(cards, nil, values, "/evidence")
	}
}
