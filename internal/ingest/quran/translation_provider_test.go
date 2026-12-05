// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/quran/translation_provider_test.go

package quran

import (
	"strings"
	"testing"

	model "github.com/lex0de/shiapedia/internal/quran"
)

func TestTanzilTranslationPreservesKeyedOriginals(t *testing.T) {
	input := "1|1|TEST ONLY [bracket], punctuation  preserved.\n# Translator: Test fixture\n"
	var got model.Verse
	notice, err := Parse(t.Context(), strings.NewReader(input), "tanzil-translation-txt-v1", func(v model.Verse) error { got = v; return nil })
	if err != nil || got.Key() != "1:1" || got.Text != "TEST ONLY [bracket], punctuation  preserved." || notice != "# Translator: Test fixture\n" {
		t.Fatal(got, notice, err)
	}
	if VersionFor("tanzil-translation-txt-v1") == ParserVersion {
		t.Fatal("new provider contract not versioned")
	}
}
