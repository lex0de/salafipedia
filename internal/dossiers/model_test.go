// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/dossiers/model_test.go

package dossiers

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestQuoteBoundaries(t *testing.T) {
	s := "مَكْتَبَةٌ · synthetic"
	start := strings.Index(s, "·")
	for _, test := range []struct {
		rangeValue *Range
		valid      bool
	}{
		{nil, true}, {&Range{0, len(s)}, true}, {&Range{0, start}, true},
		{&Range{1, start}, false}, {&Range{2, start}, false}, {&Range{0, 2}, false},
		{&Range{len(s), len(s) + 1}, false}, {&Range{-1, 3}, false},
	} {
		got, err := Quote(s, test.rangeValue)
		if (err == nil) != test.valid || err == nil && (!utf8.ValidString(got) || !strings.Contains(s, got)) {
			t.Fatalf("%+v: %q %v", test, got, err)
		}
	}
}

func TestImamiResearchOutlinesHaveNoInventedEvidence(t *testing.T) {
	for _, id := range []string{"imamah-research", "ghadir-khumm", "hadith-al-thaqalayn", "hadith-al-kisa", "succession-after-prophet", "divine-justice", "ismah-research", "occultation-research", "ziyara-research", "jafari-jurisprudence", "comparative-theology"} {
		d, err := Template(id)
		if err != nil || d.Validate() != nil || d.Author != TemplateAuthor || d.Kind != "question" {
			t.Fatal(id, err)
		}
		for _, section := range d.Sections {
			if len(section.Evidence) != 0 || section.Editorial != "" {
				t.Fatal("template asserted evidence or an editorial conclusion", id)
			}
		}
	}
}

func TestAuthoringDigest(t *testing.T) {
	d, _ := Template("tawhid-terminology")
	raw, sha, err := Canonical(d)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Read(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, roundTrip, err := Canonical(parsed)
	if err != nil || roundTrip != sha {
		t.Fatal(err)
	}
	parsed.Sections[0].Editorial = "A synthetic change."
	_, changed, err := Canonical(parsed)
	if err != nil || changed == sha {
		t.Fatal("editorial text was not bound")
	}
	if _, err := Read(strings.NewReader(strings.Replace(string(raw), `"schema":1`, `"schema":1,"quote":"uncontrolled body"`, 1))); err == nil {
		t.Fatal("unknown field accepted")
	}
	for _, raw := range [][]byte{append(append([]byte(nil), raw...), []byte("{}")...), {0xff}, bytes.Repeat([]byte(" "), MaxFileBytes+1)} {
		if _, err := Read(bytes.NewReader(raw)); err == nil {
			t.Fatal("malformed authoring accepted")
		}
	}
}

func FuzzAuthoring(f *testing.F) {
	d, _ := Template("hadith-grading")
	raw, _, _ := Canonical(d)
	f.Add(raw)
	f.Add([]byte(`{"schema":1}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		d, err := Read(bytes.NewReader(b))
		if err != nil {
			return
		}
		body, sha, err := Canonical(d)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Read(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if _, second, err := Canonical(again); err != nil || sha != second {
			t.Fatal("nonreproducible approved input")
		}
	})
}

func TestOptionalContextRange(t *testing.T) {
	ordinal := 0
	e := Evidence{Target: Target{Citation: "cite-synthetic-arabic", Version: "synthetic-arabic-v1", Ordinal: &ordinal},
		Relation: "context", Reason: "Synthetic test.", Context: "Synthetic context.", Excerpt: &Range{Start: 2, End: 6}, ContextRange: &Range{Start: 0, End: 8}}
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	e.ContextRange.Start = 3
	if err := e.Validate(); err == nil {
		t.Fatal("context range excluded part of the selected excerpt")
	}
}
