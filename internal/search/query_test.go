// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/search/query_test.go

package search

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"مَكْتَبَةٌ", "مكتبة"}, {"كـتاب", "كتاب"}, {"١٢٣ ۱۲۳", "123 123"}, {"Tawḥīd", "tawhid"}, {"ʿAqīdah", "ʿaqidah"}, {"Bid’ah", "bid'ah"}, {"أ إ آ ٱ ا", "أ إ آ ٱ ا"}, {"ى ي ة ه", "ى ي ة ه"}, {"كِتَابۚ", "كتاب"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			if got := Normalize(tc.input); got != tc.want {
				t.Fatalf("%q want %q", got, tc.want)
			}
		})
	}
}

func TestCompile(t *testing.T) {
	for _, tc := range []struct {
		input, mode string
		bad         bool
	}{
		{"quiet room", "normalized", false}, {"نص تجريبي", "normalized", false}, {`" OR * NOT near() -`, "normalized", false}, {`body:secret OR 1=1`, "exact", false}, {"", "normalized", true}, {"***", "exact", true}, {"x\x00", "normalized", true}, {strings.Repeat("a", 257), "normalized", true}, {strings.Repeat("a ", 17), "normalized", true}, {"x", "fuzzy", true}, {string([]byte{255}), "exact", true},
	} {
		t.Run(tc.input+tc.mode, func(t *testing.T) {
			q, err := Compile(tc.input, tc.mode)
			if (err != nil) != tc.bad {
				t.Fatalf("q=%+v err=%v", q, err)
			}
		})
	}
}

func FuzzCompile(f *testing.F) {
	for _, seed := range []string{`" OR 1`, "مَكْتَبَةٌ", "ʿAqīdah", "x\x00", "١٢٣"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		for _, mode := range []string{"normalized", "exact"} {
			q, err := Compile(input, mode)
			if err == nil && q.Expression == "" {
				t.Fatal("empty compiled expression")
			}
		}
	})
}
func FuzzNormalize(f *testing.F) {
	f.Add("أَ بً ١۲ ā ʿ")
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}
		normalized := Normalize(input)
		if got := Normalize(normalized); got != normalized {
			t.Fatalf("not idempotent: %q / %q", normalized, got)
		}
	})
}
