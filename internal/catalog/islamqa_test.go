// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/islamqa_test.go

package catalog

import "testing"

func FuzzIslamQAReference(f *testing.F) {
	for _, value := range []string{"islamqa 49030", "islamqa.info en 1", "الإسلام سؤال وجواب 2", "islamqa en 1/2", "tawhid"} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		ref, ok, err := ParseIslamQAReference(raw)
		if ok && err == nil && !ref.Valid() {
			t.Fatal("unvalidated provider reference")
		}
	})
}
