// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/writing_test.go

package books

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/hadith"
)

func TestWritingValidation(t *testing.T) {
	src, raw := WritingDevelopment("fatwa", "ar", "", 4)
	for _, tc := range []struct {
		name, from, to string
	}{
		{"original", "", ""},
		{"duplicate identity", `"id":"card-2"`, `"id":"card-1"`},
		{"date", "2001-01-02", "2001-02-31"},
		{"missing edition", `"edition_id":"synthetic-writing-fatwa-ar"`, `"edition_id":"wrong-edition"`},
		{"wrong role", `"role":"answer"`, `"role":"body"`},
		{"unknown contributor", `"role":"institution"`, `"role":"unknown"`},
		{"non-UTF8", "SYNTHETIC WHERE", "\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := raw
			if tc.name == "non-UTF8" {
				input = append(append([]byte{}, raw...), 0xff)
			} else if tc.from != "" {
				input = bytes.Replace(raw, []byte(tc.from), []byte(tc.to), 1)
			}
			var ar string
			report, err := Validate(t.Context(), bytes.NewReader(input), src, func(hadith.Header) error { return nil }, func(r hadith.Record) error {
				ar = r.Passages[0].Text
				return nil
			})
			if tc.name == "original" {
				if err != nil || report.Records != 4 || !strings.Contains(ar, "بِطَاقَةٌ") || !strings.Contains(ar, "\n") {
					t.Fatalf("original %v %v", report, err)
				}
			} else if err == nil {
				t.Fatal("malformed edition accepted")
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Validate(ctx, bytes.NewReader(raw), src, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil }); err == nil {
		t.Fatal("cancelled import continued")
	}
	src.Writing.MaxBytes = 128
	if _, err := Validate(t.Context(), bytes.NewReader(raw), src, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil }); err == nil {
		t.Fatal("artifact exceeded its bound")
	}
}

func FuzzWritingJSONL(f *testing.F) {
	src, raw := WritingDevelopment("article", "en", "", 2)
	f.Add(raw)
	f.Add([]byte(`{"format":null}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		_, _ = Validate(t.Context(), bytes.NewReader(body), src, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	})
}
