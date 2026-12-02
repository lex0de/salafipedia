// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/dossiers_test.go

package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/dossiers"
)

func TestDossierRoutesPrivacyAndCitations(t *testing.T) {
	h, s := hadithSite(t)
	ctx := context.Background()
	choices, err := s.DossierChoices(ctx, "cite-synthetic-mixed", "", "")
	if err != nil || len(choices) != 1 {
		t.Fatal(choices, err)
	}
	d, _ := dossiers.Template("tawhid-terminology")
	d.Slug, d.Title, d.Author = "synthetic-reader-workflow", "SYNTHETIC filing drawer dossier", "Synthetic editor"
	d.Scope, d.Limitations = "Catalogue fixture scope.", "Invented engineering data only."
	d.Sections[1].Evidence = []dossiers.Evidence{
		{Target: choices[0].Target, Relation: "context", Reason: "Shows a test passage.", Context: "The complete invented paragraph."},
		{Target: dossiers.Target{External: "islamqa-en-49030"}, Relation: "related", Reason: "Metadata reader test.", Context: "The external catalogue is used as a link."},
	}
	d.Sections[2].Editorial = "Synthetic counterposition text <b>escaped</b>."
	r, err := s.SaveDossier(ctx, d, false)
	if err != nil {
		t.Fatal(err)
	}
	assert := func(path string, status int, want, forbid string) {
		t.Helper()
		request := httptest.NewRequest("GET", path, nil)
		request.Host = "untrusted.invalid"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, request)
		body := w.Body.String()
		if w.Code != status || (want != "" && !strings.Contains(body, want)) || (forbid != "" && strings.Contains(body, forbid)) || strings.Contains(body, "untrusted.invalid") {
			t.Fatalf("%s: status %d, need %q without %q: %.500s", path, w.Code, want, forbid, body)
		}
	}
	assert("/refutations", 200, "No published dossiers", "filing drawer dossier")
	assert("/refutations/synthetic-reader-workflow/revisions/1", 404, "unavailable", "Synthetic editor")
	assert("/search?q=filing+drawer", 200, "No matching admitted text", "filing drawer dossier")
	for _, x := range []struct{ action, actor, notes string }{
		{"submit", "", ""}, {"reviewed", "Synthetic reviewer", "Private synthetic findings."}, {"publish", "Synthetic authorizer", ""},
	} {
		if err := s.DossierChange(ctx, d.Slug, r.Number, r.Digest, x.action, x.actor, x.notes); err != nil {
			t.Fatal(x.action, err)
		}
	}
	path := "/refutations/synthetic-reader-workflow"
	assert(path, 200, "&lt;script&gt;", "<script>alert('synthetic')</script>")
	assert(path, 200, "Synthetic counterposition text &lt;b&gt;", "Private synthetic findings")
	assert(path, 200, "https://library.example/refutations/synthetic-reader-workflow/revisions/1", "untrusted.invalid")
	assert(path, 200, "External catalogue metadata", "IslamQA answer quotation")
	assert(path+"?print=1", 403, "Printing is unavailable", "Markup is plain text")
	assert("/refutations?q=filing+drawer", 200, "SYNTHETIC filing drawer dossier", "Markup is plain text")
	assert("/evidence?q=filing+drawer&corpus=dossier", 200, "SYNTHETIC filing drawer dossier", "Markup is plain text")
	assert("/search?q=filing+drawer", 200, "SYNTHETIC filing drawer dossier", "Markup is plain text")
	assert("/search?q=filing+drawer&corpus=dossier", 200, "SYNTHETIC filing drawer dossier", "Markup is plain text")
	assert("/topics/tawhid", 200, "Editorial research dossiers", "Markup is plain text")
	assert("/evidence?q=IslamQA+49030&mode=reference", 200, "SYNTHETIC filing drawer dossier", "Markup is plain text")
	assert("/refutations?page=999", 400, "Invalid dossier page", "Synthetic editor")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
	if w.Code != 405 {
		t.Fatal("web administration exposed")
	}
}
