// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/editorial_test.go

package store

import (
	"context"
	"errors"
	"testing"

	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
)

func TestFidelityDoesNotAcceptSyntheticOrUnqualifiedReview(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	d := ingesttest.Build(t, "translation", "1")
	run := stageFixture(t, s, r, d, false)
	ctx := context.Background()
	for _, test := range []struct {
		digest, name           string
		acknowledge, authorize bool
		expected               error
	}{
		{run.ReportSHA256, "", true, true, ingest.ErrPermission},
		{run.ReportSHA256, "Synthetic workflow test", false, true, ingest.ErrPermission},
		{run.ReportSHA256, "Synthetic workflow test", true, false, ingest.ErrPermission},
		{"modified", "Synthetic workflow test", true, true, ingest.ErrIntegrity},
		{run.ReportSHA256, "Synthetic workflow test", true, true, ingest.ErrPermission},
	} {
		if err := s.ApproveFidelity(ctx, run.ID, test.digest, test.name, test.acknowledge, test.authorize, d.Source, r.Hash); !errors.Is(err, test.expected) {
			t.Fatal(err)
		}
	}
	got, err := s.ImportRun(ctx, run.ID)
	if err != nil || got.State != "awaiting-review" || got.Report != run.Report || got.ReportSHA256 != run.ReportSHA256 {
		t.Fatal("review state or immutable evidence changed", err)
	}
}
