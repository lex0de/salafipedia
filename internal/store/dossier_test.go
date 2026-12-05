// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/dossier_test.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/dossiers"
	"github.com/lex0de/shiapedia/internal/ingest"
)

func syntheticDossier(target dossiers.Target) dossiers.Input {
	d, _ := dossiers.Template("tawhid-terminology")
	d.Slug, d.Title, d.Question, d.Author = "synthetic-card-review", "Synthetic editorial bluebookcase", "Where is the invented card filed?", "Synthetic test editor"
	d.Scope, d.Limitations = "Invented catalogue material.", "Only test records are in scope."
	d.Contested = true
	d.Sections[1].Evidence = []dossiers.Evidence{{Target: target, Relation: "context", Reason: "Illustrative test attachment.", Context: "The whole invented reading passage is the context."}}
	d.Sections[2].Editorial = "Synthetic exercise with no competing source positions."
	return d
}

func publishSyntheticDossier(t *testing.T, s *Store, d Dossier) {
	t.Helper()
	ctx := context.Background()
	for _, a := range []struct{ action, actor, findings string }{
		{"submit", "", ""}, {"reviewed", "Synthetic test reviewer", "Invented workflow fixture only."}, {"publish", "Synthetic operator", ""},
	} {
		if err := s.DossierChange(ctx, d.Input.Slug, d.Number, d.Digest, a.action, a.actor, a.findings); err != nil {
			t.Fatal(a.action, err)
		}
	}
}

func TestDossierWorkflowAndRights(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	choices, err := s.DossierChoices(ctx, "cite-synthetic-arabic", "", "")
	if err != nil || len(choices) != 1 {
		t.Fatal(choices, err)
	}
	d := syntheticDossier(choices[0].Target)
	revision, err := s.SaveDossier(ctx, d, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Dossier(ctx, d.Slug, 1, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("draft visible", err)
	}
	if matches, _, err := s.DossierCatalogue(ctx, DossierFilter{Term: "bluebookcase"}); err != nil || len(matches) != 0 {
		t.Fatal(matches, err)
	}
	if err := s.DossierChange(ctx, d.Slug, 1, revision.Digest, "publish", "Synthetic test operator", ""); err == nil {
		t.Fatal("unauthorized publication")
	}
	if err := s.DossierChange(ctx, d.Slug, 1, strings.Repeat("0", 64), "submit", "", ""); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE dossier_revisions SET authoring='{}'`); err == nil {
		t.Fatal("revision was mutable")
	}
	if _, err := s.db.Exec(`INSERT INTO dossier_topics VALUES('synthetic-card-review',1,'fiqh')`); err == nil {
		t.Fatal("sealed content was mutable")
	}
	publishSyntheticDossier(t, s, revision)
	pub, err := s.Dossier(ctx, d.Slug, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	part := pub.Sections[1][0]
	original, err := s.Document(ctx, "synthetic-arabic", "")
	if err != nil || part.Quote != original.Original || part.Document.Original != "" || pub.CanPrint {
		t.Fatal("quote fidelity or print policy", err)
	}
	if pub.Reviewer != "Synthetic test reviewer" || pub.ReviewFindings != "" {
		t.Fatal("review attribution or private notes", pub.Reviewer)
	}
	for _, filter := range []DossierFilter{{Term: "bluebookcase"}, {Term: "editorial bluebookcase", Mode: "exact"}, {Topic: "tawhid"}, {Citation: "cite-synthetic-arabic"}} {
		matches, _, err := s.DossierCatalogue(ctx, filter)
		if err != nil || len(matches) != 1 || matches[0].Digest != revision.Digest {
			t.Fatal(filter, matches, err)
		}
	}
	d.Title = "Synthetic revision title"
	next, err := s.SaveDossier(ctx, d, true)
	if err != nil || next.Digest == revision.Digest {
		t.Fatal(next, err)
	}
	if x, _, err := s.DossierCatalogue(ctx, DossierFilter{Term: "Synthetic revision title"}); err != nil || len(x) != 0 {
		t.Fatal("private edit searchable", x, err)
	}
	publishSyntheticDossier(t, s, next)
	old, err := s.Dossier(ctx, d.Slug, 1, true)
	if err != nil || old.State != "superseded" || old.Sections[1][0].Quote != part.Quote {
		t.Fatal("historical quote was replaced", old.State, err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='deny' WHERE edition_id='synthetic-ar-edition'`); err != nil {
		t.Fatal(err)
	}
	blocked, err := s.Dossier(ctx, d.Slug, 1, true)
	if err != nil || !blocked.ReviewRequired || blocked.Sections[1][0].Quote != "" || blocked.Sections[1][0].Context != "" {
		t.Fatal("revoked evidence leak", err)
	}
	if matches, _, err := s.DossierCatalogue(ctx, DossierFilter{Citation: "cite-synthetic-arabic"}); err != nil || len(matches) != 0 {
		t.Fatal("revoked dependency searchable", matches, err)
	}
	if err := s.DossierChange(ctx, d.Slug, 2, next.Digest, "withdraw", "Synthetic operator", "Synthetic withdrawal test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Dossier(ctx, d.Slug, 1, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("withdrawn history visible", err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestDossierExternalAndInvalidTargets(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	d := syntheticDossier(dossiers.Target{External: "imami-sistani-laws"})
	r, err := s.SaveDossier(ctx, d, false)
	if err != nil {
		t.Fatal(err)
	}
	publishSyntheticDossier(t, s, r)
	pub, err := s.Dossier(ctx, d.Slug, 0, true)
	if err != nil || pub.Sections[1][0].Quote != "" || pub.Sections[1][0].Link.Source != "sistani-official" {
		t.Fatal("external metadata", err)
	}
	if m, _, err := s.DossierCatalogue(ctx, DossierFilter{Term: "official office", Mode: "normalized"}); err != nil || len(m) != 1 {
		t.Fatal(m, err)
	}
	if _, err := s.db.Exec(`UPDATE external_resources SET description='Unreviewed replacement description' WHERE id='imami-sistani-laws'`); err != nil {
		t.Fatal(err)
	}
	pub, err = s.Dossier(ctx, d.Slug, 0, true)
	if err != nil || !pub.ReviewRequired || pub.Sections[1][0].Link.Description != "" {
		t.Fatal("changed external metadata", err)
	}
	if m, _, err := s.DossierCatalogue(ctx, DossierFilter{Term: "official office", Mode: "normalized"}); err != nil || len(m) != 0 {
		t.Fatal(m, err)
	}
	d.Slug = "synthetic-invalid-target"
	zero := 0
	d.Sections[1].Evidence[0].Target = dossiers.Target{Citation: "cite-synthetic-arabic", Version: "synthetic-english-v1", Ordinal: &zero}
	if _, err := s.SaveDossier(ctx, d, false); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("cross-edition citation accepted", err)
	}
	d.Sections[1].Evidence[0].Target.Version = "synthetic-arabic-v1"
	d.Sections[1].Evidence[0].Excerpt = &dossiers.Range{Start: 1, End: 3}
	if _, err := s.SaveDossier(ctx, d, false); err == nil {
		t.Fatal("invalid UTF-8 range accepted")
	}
	list, err := s.DossierAdminList(ctx)
	if err != nil || len(list) != 1 {
		t.Fatal("failed authoring left a partial draft", list, err)
	}
}

func TestDossierChangesRequestedAndReleaseChange(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	choices, err := s.DossierChoices(ctx, "cite-synthetic-arabic", "", "")
	if err != nil || len(choices) != 1 {
		t.Fatal(choices, err)
	}
	d := syntheticDossier(choices[0].Target)
	first, err := s.SaveDossier(ctx, d, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ action, actor, findings string }{
		{"submit", "", ""}, {"changes-requested", "Synthetic reviewer", "Synthetic context needs clarification."},
	} {
		if err := s.DossierChange(ctx, d.Slug, first.Number, first.Digest, step.action, step.actor, step.findings); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DossierChange(ctx, d.Slug, first.Number, first.Digest, "publish", "Synthetic operator", ""); err == nil {
		t.Fatal("changes-requested accepted as approval")
	}
	d.Sections[1].Evidence[0].Context = "Revised synthetic context."
	second, err := s.SaveDossier(ctx, d, true)
	if err != nil || first.Digest == second.Digest {
		t.Fatal(err)
	}
	old, err := s.Dossier(ctx, d.Slug, first.Number, false)
	if err != nil || old.State != "changes-requested" || old.ReviewFindings != "Synthetic context needs clarification." {
		t.Fatal(old.State, err)
	}
	publishSyntheticDossier(t, s, second)
	before, err := s.Dossier(ctx, d.Slug, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE editions SET active_release_id=NULL WHERE id='synthetic-ar-edition'`); err != nil {
		t.Fatal(err)
	}
	after, err := s.Dossier(ctx, d.Slug, 0, true)
	if err != nil || after.State != "review-required" || after.Sections[1][0].Quote != before.Sections[1][0].Quote || after.Sections[1][0].Document.Version != before.Sections[1][0].Document.Version {
		t.Fatal("exact historical quotation changed", after.State, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Dossier(cancelled, d.Slug, 0, true); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
