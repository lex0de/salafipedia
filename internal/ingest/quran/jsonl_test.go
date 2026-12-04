// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/quran/jsonl_test.go

package quran

import (
	"strings"
	"testing"

	model "github.com/lex0de/shiapedia/internal/quran"
)

func TestLocalTranslationContractPreservesNotes(t *testing.T) {
	// Invented nonreligious text tests extraction; no real translator is credited.
	input := `{"surah":112,"ayah":1,"text":"SYNTHETIC card: ک ی","notes":["SYNTHETIC original note"],"source_id":"card-112-1"}`
	var got model.Verse
	_, err := Parse(t.Context(), strings.NewReader(input), "shiapedia-quran-jsonl-v1", func(v model.Verse) error { got = v; return nil })
	if err != nil || got.Text != "SYNTHETIC card: ک ی" || len(got.Notes) != 1 || got.UpstreamID != "card-112-1" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{`{"surah":1,"surah":2}`, `{"text":"x","source_id":"x","unexpected":true}`, `{"text":"\ud800","source_id":"x"}`, `{"text":"x"}`} {
		if _, err := Parse(t.Context(), strings.NewReader(bad), "shiapedia-quran-jsonl-v1", func(model.Verse) error { return nil }); err == nil {
			t.Fatal("malformed translation accepted", bad)
		}
	}
	if VersionFor("quranenc-csv") != ParserVersion || VersionFor("shiapedia-quran-jsonl-v1") == ParserVersion {
		t.Fatal("existing parser contract replaced")
	}
}

func FuzzKeyedTranslation(f *testing.F) {
	f.Add(`{"surah":1,"ayah":1,"text":"SYNTHETIC card","notes":[],"source_id":"1"}`)
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 1<<20 {
			t.Skip()
		}
		_, _ = Parse(t.Context(), strings.NewReader(input), "shiapedia-quran-jsonl-v1", func(model.Verse) error { return nil })
	})
}
