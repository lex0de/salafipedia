// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/openiti_v3_test.go

package books

import (
	"bufio"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/hadith"
)

func TestOpenITIV3PreservesIrregularSourceConventions(t *testing.T) {
	s, _ := Development("ar", "", 1)
	s.Book.OpenITIProfile = "imami-2026-v3"
	input := "######OpenITI#\n#META#Header#End#\n### | Test root\n### ||| Test skipped level\n### $ (1) TEST ONLY narration-shaped filing card\n#Trailing paragraph marker\n#. Literal irregular prefix\nPageV01P001\n### |EDITOR|\n#####ENDNOTES#\n# TEST ONLY original endnote\n"
	var records []hadith.Record
	var header hadith.Header
	err := openITI(t.Context(), bufio.NewScanner(strings.NewReader(input)), s, func(h hadith.Header) error { header = h; return nil }, func(r hadith.Record) error { records = append(records, r); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(header.Sections) != 3 || header.Sections[2].Parent != header.Sections[1].ID {
		t.Fatal("invented heading hierarchy", header.Sections)
	}
	var text strings.Builder
	note := false
	for _, r := range records {
		text.WriteString(r.Passages[0].Text)
		note = note || r.Passages[0].Role == "note"
	}
	for _, exact := range []string{"(1) TEST ONLY narration-shaped filing card", "Trailing paragraph marker", "#. Literal irregular prefix", "TEST ONLY original endnote"} {
		if !strings.Contains(text.String(), exact) {
			t.Fatal("source text omitted", exact)
		}
	}
	if !note {
		t.Fatal("original endnote lost")
	}
	s.Book.OpenITIProfile = "imami-2026-v2"
	if err := openITI(t.Context(), bufio.NewScanner(strings.NewReader(input)), s, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil }); err == nil {
		t.Fatal("older parser contract silently broadened")
	}
}
