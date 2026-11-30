// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/citation_test.go

package citation

import (
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
)

func TestMetadataOnlyCitation(t *testing.T) {
	d := catalog.Document{ID: "synthetic-record", Version: "synthetic-v1", Author: "Invented editor", Work: "Synthetic work", Locator: "fixture item 1", Original: "not licensed for export"}
	actual := Reference("https://canonical.example", d)
	for _, want := range []string{"Invented editor", "fixture item 1", "https://canonical.example/documents/synthetic-record/versions/synthetic-v1"} {
		if !strings.Contains(actual, want) {
			t.Fatal(actual)
		}
	}
	for _, unwanted := range []string{d.Original, "page", "volume"} {
		if strings.Contains(actual, unwanted) {
			t.Fatal(actual)
		}
	}
}
