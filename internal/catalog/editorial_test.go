// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/editorial_test.go

package catalog

import "testing"

func TestS2EditorialPolicyCannotBeOverriddenByHistoricalRegistry(t *testing.T) {
	r, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range r.Sources {
		if source.ID == "tanzil-uthmani-hafs" && !source.EditoriallyEligible() {
			t.Fatal("shared Arabic Quran excluded")
		}
		if source.EditorialClass() == "historical-excluded" {
			source.Tradition = "imami"
			if source.EditoriallyEligible() || source.CatalogueEligible() {
				t.Fatalf("historical identity reactivated: %s", source.ID)
			}
		}
	}
	for _, source := range []Source{{ID: "unclassified-old-edition"}, {ID: "alternate-provider", Tradition: "imami", URL: "https://islamqa.info/en/answers/1"}} {
		if source.EditoriallyEligible() {
			t.Fatal("unclassified or excluded provider admitted", source.ID)
		}
	}
}
