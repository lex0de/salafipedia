// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/openiti_test.go

package books

import (
	"context"
	"os"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
)

func TestRetainedOpenITI(t *testing.T) {
	location := os.Getenv("SALAFIPEDIA_OPENITI_TEST_FILE")
	if location == "" {
		t.Skip("private artifact not supplied")
	}
	f, err := os.Open(location)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	registry, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var s catalog.Source
	for _, source := range registry.Sources {
		if source.ID == "openiti-wasitiyyah-jk000359" {
			s = source
		}
	}
	if s.Book == nil {
		t.Fatal("pinned source absent")
	}

	report, err := Validate(context.Background(), f, s, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if report.Records != 50 || report.Pages != 46 || report.Volumes != 1 || report.Sections != 6 {
		t.Fatal(report)
	}
	t.Logf("%+v", report)
}
