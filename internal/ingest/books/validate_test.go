// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/validate_test.go

package books

import (
	"bytes"
	"context"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
)

func parseTest(s catalog.Source, b []byte) (Report, error) {
	return Validate(context.Background(), bytes.NewReader(b), s, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
}
func TestBookJSONLines(t *testing.T) {
	source, b := Development("en", "", 4)
	r, err := parseTest(source, b)
	if err != nil || r.Records != 4 || r.Sections != 2 || r.Volumes != 2 || r.Notes != 2 || r.References != 1 {
		t.Fatal(r, err)
	}
	for _, tc := range [][2]string{{`"parent":"cards"`, `"parent":"absent"`}, {`"basis":"print"`, `"basis":"guess"`}, {`"volume":"2"`, `"volume":"3"`}, {"card-4", "card-2"}, {`"store":"allow"`, `"store":"deny"`}, {"https://example.org/fixture", "javascript:alert(1)"}} {
		data := bytes.ReplaceAll(b, []byte(tc[0]), []byte(tc[1]))
		if bytes.Equal(b, data) {
			t.Fatal("mutation absent", tc)
		}
		if _, err := parseTest(source, data); err == nil {
			t.Fatal("accepted", tc)
		}
	}
	source.Book.MaxBytes = int64(len(b) - 1)
	if _, err := parseTest(source, b); err == nil {
		t.Fatal("oversized artifact accepted")
	}
}
func FuzzBookJSONLines(f *testing.F) {
	source, b := Development("en", "", 2)
	f.Add(b)
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 1<<20 {
			_, _ = parseTest(source, b)
		}
	})
}
func FuzzOpenITI(f *testing.F) {
	source, _ := Development("ar", "", 2)
	source.Book.Format = "openiti-markdown"
	f.Add([]byte("######OpenITI#\n#META#Header#End#\n### | عنوان تجريبي\n# بطاقة @P02 نص PageV02P001\n~~ متابعة\n"))
	f.Add([]byte("######OpenITI#\n#META#Header#End#\n### || malformed\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 1<<20 {
			_, _ = parseTest(source, b)
		}
	})
}
