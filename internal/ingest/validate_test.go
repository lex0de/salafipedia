// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/validate_test.go

package ingest_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
	parser "github.com/lex0de/salafipedia/internal/ingest/quran"
	"github.com/lex0de/salafipedia/internal/quran"
)

func TestCompleteIndependentFixtures(t *testing.T) {
	for _, role := range []string{"arabic", "translation", "transliteration"} {
		t.Run(role, func(t *testing.T) {
			d := ingesttest.Build(t, role, "1")
			var report ingest.Report
			count := 0
			_, err := ingest.Validate(context.Background(), bytes.NewReader(d.Body), d.Source.Quran, &report, func(v quran.Verse) error {
				if ingest.RecordHash(v) != ingest.RecordHash(d.Records[count]) {
					t.Fatalf("original changed at %s", v.Key())
				}
				count++
				return nil
			})
			if err != nil || !report.Valid || report.Records != 6236 || report.Surahs != 114 || count != 6236 {
				t.Fatalf("report=%+v error=%v", report, err)
			}
			if role == "arabic" && report.Headers != 112 {
				t.Fatal(report.Headers)
			}
			if role == "translation" && report.NoteBlocks != 114 {
				t.Fatal(report.NoteBlocks)
			}
		})
	}
}

func TestMalformedStructuralFixtures(t *testing.T) {
	d := ingesttest.Build(t, "arabic", "1")
	for _, tc := range []struct {
		name string
		body []byte
	}{
		{"partial", d.Body[:len(d.Body)/2]},
		{"missing-key", bytes.Replace(d.Body, []byte(`index="2" text=`), []byte(`index="3" text=`), 1)},
		{"duplicate", bytes.Replace(d.Body, []byte(`index="2" text=`), []byte(`index="1" text=`), 1)},
		{"no-heading", bytes.Replace(d.Body, []byte(` bismillah="SYNTHETIC OPENING; NOT RELIGIOUS TEXT"`), nil, 1)},
		{"extra-key", bytes.Replace(d.Body, []byte(`index="114" name=`), []byte(`index="115" name=`), 1)},
		{"xml-entity", []byte(`<!DOCTYPE quran [<!ENTITY x SYSTEM "file:///etc/passwd">]><quran>&x;</quran>`)},
		{"namespace", []byte(`<quran xmlns="urn:other"></quran>`)},
		{"invalid-utf8", bytes.Replace(d.Body, []byte("SYNTHETIC"), []byte{0xff}, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var report ingest.Report
			_, err := ingest.Validate(context.Background(), bytes.NewReader(tc.body), d.Source.Quran, &report, func(quran.Verse) error { return nil })
			if err == nil || report.Valid {
				t.Fatal("malformed data passed")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var report ingest.Report
	if _, err := ingest.Validate(ctx, bytes.NewReader(d.Body), d.Source.Quran, &report, func(quran.Verse) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestAcquisitionFailClosed(t *testing.T) {
	d := ingesttest.Build(t, "translation", "1")
	path := d.Write(t)
	dir := t.TempDir()
	for _, permission := range []string{"deny", "unknown"} {
		s := d.Source
		s.Rights.Permissions = map[string]string{"fetch": permission, "store": "allow"}
		if _, err := ingest.Acquire(context.Background(), dir, s, "/missing", false); !errors.Is(err, ingest.ErrPermission) {
			t.Fatal("permission not checked first", err)
		}
	}
	if _, err := ingest.Acquire(context.Background(), dir, d.Source, "", true); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("synthetic network", err)
	}
	d.Source.Quran.SHA256 = strings.Repeat("0", 64)
	if _, err := ingest.Acquire(context.Background(), dir, d.Source, path, false); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("bad hash", err)
	}
	d = ingesttest.Build(t, "translation", "1")
	link := path + "-symlink"
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := ingest.Acquire(context.Background(), dir, d.Source, link, false); err == nil {
		t.Fatal("symlink accepted")
	}
	d.Source.Quran.MaxBytes = 100
	d.Source.Quran.Bytes = 100
	if _, err := ingest.Acquire(context.Background(), dir, d.Source, path, false); err == nil {
		t.Fatal("oversized artifact accepted")
	}
}

func TestCSVOriginalNotesAndBoundaries(t *testing.T) {
	front := "\"Translation Info: synthetic\",,,,\nid,sura,aya,translation,footnotes\n"
	input := front + "1,1,1,\"SYNTHETIC [text] (test)\",\"one\r\ntwo, \"\"three\"\"\"\n"
	_, err := parser.Parse(context.Background(), strings.NewReader(input), "quranenc-csv", func(v quran.Verse) error {
		if v.Notes[0] != "one\r\ntwo, \"three\"" || v.Text != "SYNTHETIC [text] (test)" {
			t.Fatalf("changed fields: %+v", v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{front + "1,1,1,\"unclosed", front + "1,1,1,\"text\"oops,note\n", front + "2,1,1,text,note\n", front + "1,1,1," + strings.Repeat("x", (1<<20)+1) + ",note\n", front + "1,1,1,text," + string([]byte{0xff}) + "\n"} {
		if _, err := parser.Parse(context.Background(), strings.NewReader(body), "quranenc-csv", func(quran.Verse) error { return nil }); err == nil {
			t.Fatal("bad CSV accepted")
		}
	}
}

func FuzzQuranParsers(f *testing.F) {
	f.Add("<quran/>", uint8(0))
	f.Add("1|1|SYNTHETIC", uint8(2))
	f.Add("\"Translation Info: test\",,,,\nid,sura,aya,translation,footnotes\n1,1,1,text,note", uint8(1))
	f.Fuzz(func(t *testing.T, input string, which uint8) {
		if len(input) > 2<<20 {
			t.Skip()
		}
		formats := []string{"tanzil-xml", "quranenc-csv", "tanzil-transliteration-txt"}
		_, _ = parser.Parse(context.Background(), strings.NewReader(input), formats[int(which)%3], func(quran.Verse) error { return nil })
	})
}
