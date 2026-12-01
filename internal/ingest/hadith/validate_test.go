// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/hadith/validate_test.go

package hadith

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	model "github.com/lex0de/salafipedia/internal/hadith"
)

func TestLocalContract(t *testing.T) {
	source, body := Development("ar", "1", "")
	var records []model.Record
	report, err := Validate(context.Background(), bytes.NewReader(body), source.Hadith, source.ID, func(model.Header) error { return nil }, func(v model.Record) error { records = append(records, v); return nil })
	if err != nil || report.Records != 6 || report.Books != 2 || report.Chapters != 2 || report.Grades != 2 || report.InventorySHA256 != source.Hadith.InventorySHA256 {
		t.Fatal(report, err)
	}
	if records[5].Numbers[0].Value != "9007199254740993" || records[4].Numbers[0].Value != "12/45" || !strings.Contains(records[0].Passages[0].Text, "نَصٌّ") {
		t.Fatal("original strings changed")
	}
	for _, tc := range []struct {
		name   string
		change func([]byte) []byte
	}{
		{"duplicate-id", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"id":"sample-2"`), []byte(`"id":"sample-1"`), 1)
		}},
		{"wrong-edition", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"edition_id":"synthetic-hadith-ar"`), []byte(`"edition_id":"another"`), 1)
		}},
		{"unknown-fields", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"id":"sample-1"`), []byte(`"unknown":1,"id":"sample-1"`), 1)
		}},
		{"duplicate-json", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"id":"sample-1"`), []byte(`"id":"other","id":"sample-1"`), 1)
		}},
		{"wrong-parent", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"chapter":"chapter-a"`), []byte(`"chapter":"chapter-b"`), 1)
		}},
		{"unsafe-url", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"url":""`), []byte(`"url":"javascript:alert(1)"`), 1)
		}},
		{"incomplete", func(b []byte) []byte { return b[:bytes.LastIndex(b[:len(b)-1], []byte("\n"))+1] }},
		{"bad-utf8", func(b []byte) []byte { return append([]byte{0xff}, b...) }},
		{"oversized-line", func(b []byte) []byte { return []byte(strings.Repeat("x", 1<<20+1)) }},
		{"numeric-conversion", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"value":"9007199254740993"`), []byte(`"value":9007199254740993`), 1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Validate(context.Background(), bytes.NewReader(tc.change(body)), source.Hadith, source.ID, func(model.Header) error { return nil }, func(model.Record) error { return nil })
			if err == nil {
				t.Fatal("malformed artifact accepted")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Validate(ctx, bytes.NewReader(body), source.Hadith, source.ID, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil {
		t.Fatal("cancellation ignored")
	}
}
func FuzzLocalParser(f *testing.F) {
	s, b := Development("en", "1", "")
	f.Add(b)
	f.Add([]byte("{}\n{}\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 2<<20 {
			t.Skip()
		}
		_, _ = Validate(context.Background(), bytes.NewReader(b), s.Hadith, s.ID, func(model.Header) error { return nil }, func(model.Record) error { return nil })
	})
}
func TestNoSyntheticScholarlyAttribution(t *testing.T) {
	_, b := Development("en", "1", "")
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n"))[1:] {
		var v model.Record
		if err := json.Unmarshal(line, &v); err != nil {
			t.Fatal(err)
		}
		for _, p := range v.Passages {
			if p.Role == "grade" && !strings.HasPrefix(p.Scholar, "SYNTHETIC") {
				t.Fatal("real scholar invented")
			}
		}
	}
}

func TestRepeatedNumberDoesNotEraseDistinctReports(t *testing.T) {
	source, body := Development("en", "1", "")
	body = bytes.Replace(body, []byte(`"scheme":"provider","value":"1a"`), []byte(`"scheme":"provider","value":"1"`), 1)
	report, err := Validate(context.Background(), bytes.NewReader(body), source.Hadith, source.ID, func(model.Header) error { return nil }, func(model.Record) error { return nil })
	if err != nil || report.Records != 6 {
		t.Fatal("source numbering ambiguity discarded a unique report", report, err)
	}
}

func TestComponentAcquisitionPermissions(t *testing.T) {
	source, body := Development("en", "1", "")
	for _, operation := range []string{"fetch", "store"} {
		for _, decision := range []string{"deny", "unknown"} {
			bad := bytes.Replace(body, []byte(`"`+operation+`":"allow"`), []byte(`"`+operation+`":"`+decision+`"`), 1)
			if _, err := Validate(context.Background(), bytes.NewReader(bad), source.Hadith, source.ID, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil {
				t.Fatal("component permission ignored", operation, decision)
			}
		}
	}
}
