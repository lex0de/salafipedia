// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/hadith/hadith_test.go

package hadith

import "testing"

func TestReferences(t *testing.T) {
	for _, tc := range []struct{ input, collection, number string }{
		{"Bukhari 1", "bukhari", "1"}, {"Sahih al-Bukhari ١a", "bukhari", "1a"}, {"Sahih Bukhari 1b", "bukhari", "1b"}, {"البخاري ۱۲/۴۵", "bukhari", "12/45"}, {"Muslim 1907a", "muslim", "1907a"}, {"Abu Dawood 1035", "abudawud", "1035"}, {"Tirmidhi 2516", "tirmidhi", "2516"}, {"Nasai 4990", "nasai", "4990"}, {"Ibn Majah 224", "ibnmajah", "224"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			r, ok, err := Resolve(tc.input)
			if err != nil || !ok || r.Collection != tc.collection || r.Number != tc.number {
				t.Fatalf("%+v %t %v", r, ok, err)
			}
		})
	}
	r, ok, err := Resolve("Bukhari [edition-one;provider] 1")
	if err != nil || !ok || r.Edition != "edition-one" || r.Scheme != "provider" {
		t.Fatal(r, ok, err)
	}
	for _, s := range []string{"Bukhari -1", "Muslim 1.2", "Bukhari 1e3", "Bukhari ../../../1"} {
		if _, ok, err := Resolve(s); !ok || err == nil {
			t.Errorf("invalid reference accepted: %s", s)
		}
	}
	for _, s := range []string{"2:255", "112", "unknown 1", "Bukharii 1"} {
		if _, ok, _ := Resolve(s); ok {
			t.Errorf("unrecognized alias inferred: %s", s)
		}
	}
}
func FuzzReference(f *testing.F) {
	for _, s := range []string{"Bukhari 1a", "البخاري ١", "Muslim [edition;provider] 12/45", "2:255"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		r, ok, err := Resolve(s)
		if ok && err == nil && !ValidNumber(r.Number) {
			t.Fatal("invalid accepted number")
		}
	})
}
