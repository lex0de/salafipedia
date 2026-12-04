// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/books/semantic_test.go

package books

import "testing"

func TestSourceAttestedLocators(t *testing.T) {
	for _, s := range []SemanticLocator{
		{Kind: "tafsir", Locator: "112:1-4", FirstSurah: 112, FirstAyah: 1, LastSurah: 112, LastAyah: 4, Evidence: "Synthetic mapping test; no religious quotation"},
		{Kind: "ruling", Locator: "1", Classification: "obligatory-precaution", Evidence: "Synthetic classification test"},
		{Kind: "ziyarat", Locator: "a", Occasions: []string{"friday"}, Evidence: "Synthetic occasion test"},
	} {
		if err := s.Validate(); err != nil {
			t.Fatal(s, err)
		}
	}
	for _, s := range []SemanticLocator{
		{Kind: "tafsir", Locator: "112:5", FirstSurah: 112, FirstAyah: 5, LastSurah: 112, LastAyah: 5, Evidence: "Synthetic invalid key"},
		{Kind: "tafsir", Locator: "x", FirstSurah: 113, FirstAyah: 1, LastSurah: 112, LastAyah: 1, Evidence: "Synthetic reversed range"},
		{Kind: "ruling", Locator: "1", Classification: "unanimous", Evidence: "Synthetic unsupported inference"},
		{Kind: "sermon", Locator: "1", Classification: "fatwa", Evidence: "Synthetic wrong category"},
		{Kind: "supplication", Locator: "1", Occasions: []string{"guaranteed-reward"}, Evidence: "Synthetic invented practice"},
		{Kind: "ruling", Locator: "1"},
	} {
		if err := s.Validate(); err == nil {
			t.Fatal("unqualified metadata accepted", s)
		}
	}
}
