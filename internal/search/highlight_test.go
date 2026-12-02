// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/search/highlight_test.go

package search

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestOriginalHighlight(t *testing.T) {
	for _, test := range []struct {
		source, query, match string
		tier                 int
	}{
		{"<script>مَكْـتَبَةٌۚ!</script>", "مكتبة", "مَكْـتَبَةٌۚ", 2},
		{"قَرَأَ كتابًا", "قرا", "", 2},
		{"أَثَر إِثْر آثَار", "اثر", "", 2},
		{"هُدَى هُدِيَّ", "هدي", "هُدِيَّ", 2},
		{"هُدَى", "هدي", "", 2},
		{"رَحْمَةٌ", "رحمه", "", 2},
		{"كِتَٰبٌ", "كتاب", "", 2},
		{"آيَةٌ ٢٥٥", "255", "٢٥٥", 2},
		{"۱۲۳", "123", "۱۲۳", 2},
		{"Tawḥīd, exact wording", "tawhid", "Tawḥīd", 2},
		{"بَابُ التَّوْحِيدِ", "tawheed", "التَّوْحِيدِ", 4},
		{"a quiet, reading room", "quiet reading", "quiet, reading", 2},
		{"مختصر", "tawhid", "", 4},
		{"عَقِيدَةٌ", "عَقِيدَة", "عَقِيدَةٌ", 1},
	} {
		t.Run(test.source+test.query, func(t *testing.T) {
			got := Highlight(test.source, test.query, test.tier)
			if got.Match != test.match || !strings.Contains(test.source, got.Before+got.Match+got.After) {
				t.Fatalf("original range = %#v, expected match %q", got, test.match)
			}
		})
	}
	got := Highlight(strings.Repeat("אַ ", 170)+"كتاب"+strings.Repeat(" تَ", 170), "كتاب", 1)
	if !got.OmittedBefore || !got.OmittedAfter || got.Match != "كتاب" || !utf8.ValidString(got.Before+got.Match+got.After) {
		t.Fatal(got)
	}
}

func TestTerminologyIsOptIn(t *testing.T) {
	for _, input := range []string{"Tawḥīd", "tawheed", "التَّوحِيد"} {
		if !slices.Contains(Aliases(input), "tawhid") && !slices.Contains(Aliases(input), "التوحيد") {
			t.Fatal(input)
		}
	}
	for _, input := range []string{"arbitrary English", "the tawhid", "tawhid shirk"} {
		if len(Aliases(input)) != 0 {
			t.Fatal(input)
		}
	}
	for _, input := range []string{"aqeedah", "ʿaqīdah", "bid'ah", "bidʿah", "usul al-fiqh"} {
		strict, err := Compile(input, "normalized")
		if err != nil {
			t.Fatal(err)
		}
		expanded, err := Compile(input, "expanded")
		if err != nil || strict.Expression != expanded.Expression || strict.Expansion == expanded.Expansion {
			t.Fatal(input, err)
		}
	}
}

func FuzzHighlight(f *testing.F) {
	f.Add("آية مَكْـتَبَةٌ و ۱۲۳", "مكتبة", 2)
	f.Add("literal <markup> and punctuation", "<markup>", 1)
	f.Fuzz(func(t *testing.T, source, query string, tier int) {
		if !utf8.ValidString(source) || !utf8.ValidString(query) || len(source) > 16384 || len(query) > 1024 {
			return
		}
		h := Highlight(source, query, tier)
		if combined := h.Before + h.Match + h.After; !utf8.ValidString(combined) || !strings.Contains(source, combined) {
			t.Fatal(h)
		}
	})
}
