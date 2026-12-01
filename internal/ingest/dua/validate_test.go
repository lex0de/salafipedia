// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/dua/validate_test.go

package dua_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	model "github.com/lex0de/salafipedia/internal/dua"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest/dua"
	parser "github.com/lex0de/salafipedia/internal/ingest/hadith"
)

func validate(body []byte) error {
	source, _ := dua.Development("en", nil)
	_, err := parser.Validate(context.Background(), bytes.NewReader(body), source.Dua, source.ID, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	return err
}
func TestDuaValidation(t *testing.T) {
	_, body := dua.Development("en", nil)
	if err := validate(body); err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][2]string{{"card-evening", "card-morning"}, {`"minimum":2`, `"minimum":0`}, {`"maximum":4`, `"maximum":1`}, {`"kind":"chapter"`, `"kind":"book"`}, {`"origin":"source"`, `"origin":"guess"`}, {`"role":"translation"`, `"role":"transliteration"`}, {`"state":"unresolved"`, `"state":"verified-local"`}, {`"fetch":"allow"`, `"fetch":"unknown"`}} {
		b := bytes.ReplaceAll(body, []byte(tc[0]), []byte(tc[1]))
		if bytes.Equal(b, body) || validate(b) == nil {
			t.Fatal(tc)
		}
	}
	for _, b := range [][]byte{nil, body[:len(body)/2], bytes.Repeat([]byte("x"), 1<<20+1), {255}} {
		if validate(b) == nil {
			t.Fatal("malformed input accepted")
		}
	}
}
func FuzzDuaExport(f *testing.F) {
	_, b := dua.Development("en", nil)
	f.Add(b)
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) <= 2<<20 {
			_ = validate(input)
		}
	})
}

func TestDocumentedExample(t *testing.T) {
	b, err := os.ReadFile("testdata/synthetic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	source, _ := dua.Development("en", nil)
	spec := source.Dua
	spec.EditionID = "synthetic-dua-example"
	spec.ExpectedRecords = 1
	spec.InventorySHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("blue-card\n")))
	report, err := parser.Validate(context.Background(), bytes.NewReader(b), spec, spec.EditionID, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	if err != nil || report.Records != 1 || report.Repetitions != 0 || report.References != 0 {
		t.Fatal(report, err)
	}
}

func TestOptionalReferenceAndContextEvidence(t *testing.T) {
	_, b := dua.Development("en", nil)
	lines := bytes.Split(bytes.TrimSuffix(b, []byte("\n")), []byte("\n"))
	var v hadith.Record
	if err := json.Unmarshal(lines[1], &v); err != nil {
		t.Fatal(err)
	}
	reference := v.Passages[2]
	reference.Detail = &model.Detail{State: "ambiguous"}
	v.Passages = append(v.Passages, reference)
	reference.Detail = &model.Detail{State: "verified-external", Target: "https://example.org/catalogue", Reference: "SYNTHETIC source ledger"}
	v.Passages = append(v.Passages, reference)
	context := v.Passages[1]
	context.Detail = &model.Detail{Topic: "reading", Origin: "editorial", Reference: "SYNTHETIC card catalogue"}
	v.Passages = append(v.Passages, context)
	for _, tc := range []struct{ name, role, text string }{{"annotation", "note", "SYNTHETIC [note] <b>literal</b>"}, {"source benefit", "virtue", "SYNTHETIC benefit of a card index"}, {"assessment", "grade", "SYNTHETIC label only"}} {
		p := v.Passages[0]
		p.Role = tc.role
		p.Text = tc.text
		p.Reference = "SYNTHETIC card ledger"
		if tc.role == "grade" {
			p.Scholar = "SYNTHETIC assessor"
			p.Work = "SYNTHETIC register"
			p.Verification = "unverified"
			p.Revision = "1"
		}
		v.Passages = append(v.Passages, p)
	}
	check := func() error {
		line, err := json.Marshal(v)
		if err != nil {
			return err
		}
		lines[1] = line
		return validate(bytes.Join(lines, []byte("\n")))
	}
	if err := check(); err != nil {
		t.Fatal(err)
	}
	v.Passages[len(v.Passages)-1].Scholar = ""
	if err := check(); err == nil {
		t.Fatal("unattributed assessment")
	}
	v.Passages = v.Passages[:len(v.Passages)-1]
	for i := range v.Passages {
		p := &v.Passages[i]
		if p.Detail != nil && p.Detail.State == "verified-external" {
			p.Detail.Target = "file:///private"
			break
		}
	}
	if err := check(); err == nil {
		t.Fatal("unreviewable external link")
	}
}
