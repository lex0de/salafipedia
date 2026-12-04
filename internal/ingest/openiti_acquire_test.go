// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/openiti_acquire_test.go

package ingest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
)

func TestOpenITIAcquisitionRequiresExactEditionPin(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var exact catalog.Source
	for _, s := range r.Sources {
		if s.ID == "openiti-qawaid-jk006873" {
			exact = s
		}
	}
	want, err := ProviderURL(exact)
	if err != nil || !strings.HasSuffix(want, "/1206IbnCabdWahhab.QawacidArbaca.JK006873-ara1") {
		t.Fatal(want, err)
	}
	for _, url := range []string{
		strings.Replace(want, *exact.Upstream.Commit, "main", 1),
		strings.Replace(want, "raw.githubusercontent.com", "example.org", 1),
		want + "?other=1",
		want + ".yml",
	} {
		changed := exact
		changed.Acquisition.URL = &url
		if _, err := ProviderURL(changed); !errors.Is(err, ErrPermission) {
			t.Fatal("unexpected location accepted", url, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Acquire(ctx, t.TempDir(), exact, "", true); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled network acquisition", err)
	}
}
