// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/hadith_test.go

package citation

import (
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
)

func TestHadithCitationFields(t *testing.T) {
	d := catalog.Document{ID: "synthetic-doc", Version: "synthetic-version", Work: "SYNTHETIC work", Author: "SYNTHETIC compiler", Edition: "SYNTHETIC edition", Translator: "SYNTHETIC translator", SourceID: "synthetic-source", Locator: "provider 12/45", UpstreamVersion: "source-v1"}
	c := Hadith("https://library.example", d, "bukhari", []hadith.Number{{Scheme: "provider", Value: "12/45"}}, "book 1; chapter 1")
	for _, v := range []string{"SYNTHETIC compiler", "SYNTHETIC translator", "provider: 12/45", "source-v1", "/documents/synthetic-doc/versions/synthetic-version"} {
		if !strings.Contains(c, v) {
			t.Fatal("missing actual field", v)
		}
	}
	g := Grade(hadith.Component{Scholar: "SYNTHETIC reviewer", Work: "SYNTHETIC register", GradingEdition: "SYNTHETIC printing 2", Reference: "synthetic-locator", Revision: "assertion-v2", SourceID: "synthetic-grade-source", Verification: "unverified"}, c)
	if !strings.Contains(g, "SYNTHETIC printing 2") || !strings.Contains(g, "unverified") || strings.Contains(g, "page 1") {
		t.Fatal(g)
	}
}
