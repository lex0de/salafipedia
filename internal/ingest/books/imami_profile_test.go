// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/imami_profile_test.go

package books

import (
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/hadith"
)

func TestObservedOpenITIV2Structures(t *testing.T) {
	s, _ := Development("ar", "", 4)
	s.Book.Format = "openiti-markdown"
	s.Book.CorpusURI = "0123Synthetic.Cards.Test-ara1"
	s.Book.OpenITIProfile = "imami-2026-v2"
	input := "\ufeff######OpenITI#\n#META#Header#End#\n# @HAD044 SYNTHETIC first %~% second\nUnprefixed synthetic card\nPageV01P2\n"
	var originals []string
	_, err := validate(t.Context(), strings.NewReader(input), s, func(hadith.Header) error { return nil }, func(r hadith.Record) error { originals = append(originals, r.Passages[0].Text); return nil }, false)
	if err != nil || len(originals) != 2 || originals[0] != "SYNTHETIC first \n second" || originals[1] != "Unprefixed synthetic card" {
		t.Fatal(originals, err)
	}
	s.Book.OpenITIProfile = "preserve-inline-bars"
	if _, err := Inventory(t.Context(), strings.NewReader(input), s); err == nil {
		t.Fatal("legacy parser contract changed")
	}
}
