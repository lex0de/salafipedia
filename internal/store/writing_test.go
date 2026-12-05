// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/writing_test.go

package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/search"
)

func TestWritingPublicationAndRights(t *testing.T) {
	ctx := context.Background()
	s, registry, _ := newLibrary(t, true)
	if err := s.SeedWritingDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	ar, raw := books.WritingDevelopment("fatwa", "ar", "", 4)
	run, err := s.localBookFixture(ctx, ar, raw, registry.Hash)
	if err != nil || run.State != "published" {
		t.Fatalf("idempotency: %s, %v", run.State, err)
	}
	for _, test := range []struct {
		words, mode, field, lang string
		count                    int
	}{
		{"بطاقة", "normalized", "answer", "ar", 4},
		{"بِطَاقَةٌ", "exact", "answer", "ar", 4},
		{"sorting drawer", "exact", "question", "en", 1},
		{"sorting drawer", "exact", "answer", "en", 0},
		{"writingprivatecanary", "normalized", "", "en", 0},
	} {
		q, err := search.Compile(test.words, test.mode)
		if err != nil {
			t.Fatal(err)
		}
		q.Corpus, q.Field, q.Language, q.Institution = "fatwa", test.field, test.lang, "synthetic-review-board"
		page, err := s.Search(ctx, q, "")
		if err != nil || len(page.Documents) != test.count {
			t.Fatalf("search %#v: got %d, %v", test, len(page.Documents), err)
		}
	}
	cards, err := s.Writings(ctx, WritingFilter{Kind: "fatwa", Language: "en", Agent: "synthetic-review-board", Number: "C-1"})
	if err != nil || len(cards) != 1 {
		t.Fatalf("number lookup: %v %v", cards, err)
	}
	c := cards[0]
	d, err := s.ReadWriting(ctx, "fatwa", c.Source, c.ID, c.Version)
	if err != nil || len(d.Credits) != 4 || d.Author != "SYNTHETIC review board" || len(d.Links) != 2 || d.Translator == "" {
		t.Fatalf("record attribution and relationships: %+v %v", d, err)
	}
	var target string
	err = s.db.QueryRowContext(ctx, `SELECT version_id FROM writing_entries we JOIN editions e ON e.id=we.edition_id WHERE e.source_id=? AND we.upstream_id='card-1'`, ar.ID).Scan(&target)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE rights_grants SET display='deny' WHERE source_id=?`, ar.ID); err != nil {
		t.Fatal(err)
	}
	d, err = s.ReadWriting(ctx, "fatwa", c.Source, c.ID, c.Version)
	if err != nil || len(d.Links) != 1 {
		t.Fatalf("withdrawn translation metadata: %v %v", d.Links, err)
	}
	if _, err := s.ReadWriting(ctx, "fatwa", ar.ID, writingDocument(ar.Writing.EditionID, "card-1"), target); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("withdrawn historical target: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE writing_components SET display='unknown' WHERE passage_id=(SELECT id FROM passages WHERE version_id=? AND ordinal=0)`, c.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Citation(ctx, d.CitationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("restricted historical citation: %v", err)
	}
}

func TestWritingReviewAndRollback(t *testing.T) {
	ctx := context.Background()
	s, registry, _ := newLibrary(t, true)
	src, raw := books.WritingDevelopment("article", "en", "", 4)
	raw = bytes.Replace(raw, []byte(`"agent":"synthetic-editor-a"`), []byte(`"agent":"permanent-committee"`), 1)
	src.Writing.SHA256, src.Writing.Bytes = ingest.Hash(raw), int64(len(raw))
	run, err := s.localBookFixture(ctx, src, raw, registry.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, src, registry.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("unapproved publication", err)
	}
	if err := s.ApproveImport(ctx, run.ID, strings.Repeat("0", 64), "Synthetic test reviewer", true, true, src, registry.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("invalid review hash", err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic test reviewer", true, true, src, registry.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, src, registry.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("invalid production/synthetic contributor", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM writing_entries`).Scan(&n); err != nil || n != 0 {
		t.Fatal("failed transaction left records", n, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	production, _, _ := newLibrary(t, false)
	if _, err := production.localBookFixture(ctx, src, raw, registry.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("synthetic run entered production", err)
	}
}

func TestQualifiedWritingEdition(t *testing.T) {
	ctx := context.Background()
	s, registry, archiveDir := newLibrary(t, false)
	src, raw := books.WritingDevelopment("article", "en", "", 1)
	id := "test-authorized-writing"
	src.Tradition = "imami"
	raw = bytes.ReplaceAll(raw, []byte(src.ID), []byte(id))
	raw = bytes.ReplaceAll(raw, []byte("synthetic-editor-a"), []byte("credit-"+id+"-editor"))
	src.ID, src.Writing.EditionID, src.Editions[0].ID = id, id, id
	src.URL = "https://example.org/test-edition"
	src.Translators = []string{}
	src.Formats = []string{"jsonl"}
	src.Blockers = []string{}
	src.Rights.Conditions = []string{}
	src.Editions[0].Authors = src.Authors
	src.Editions[0].Translators = []string{}
	src.Writing.Synthetic = false
	src.Verification.Date = "2026-12-01"
	src.Writing.SHA256, src.Writing.Bytes = ingest.Hash(raw), int64(len(raw))
	src.Writing.WritingContributors = []catalog.WritingContributor{{ID: "credit-" + id + "-editor", Name: "TEST ONLY invented editor", Kind: "person", Evidence: src.URL}}
	src.Acquisition.Hash = &src.Writing.SHA256
	parser := src.LocalParser()
	src.Acquisition.Parser = &parser
	src.Rights.Evidence = []string{src.URL}
	revised := *registry
	revised.Sources = append(revised.Sources, src)
	b, err := json.Marshal(revised)
	if err != nil {
		t.Fatal(err)
	}
	withEdition, err := catalog.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, withEdition, "test"); err != nil {
		t.Fatal(err)
	}
	denied := src
	denied.Rights.Permissions = map[string]string{"fetch": "deny", "store": "allow", "index": "allow", "display": "allow", "export": "deny", "redistribute": "deny"}
	if _, err := s.localBookFixture(ctx, denied, raw, withEdition.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("acquisition with denied fetch", err)
	}
	run, err := s.localBookFixture(ctx, src, raw, withEdition.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Test-only reviewer", true, false, src, withEdition.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("review without publication authority accepted", err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Test-only reviewer", true, true, src, withEdition.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, src, withEdition.Hash); err != nil {
		t.Fatal(err)
	}
	d, err := s.ReadWriting(ctx, "article", id, writingDocument(id, "card-1"), "")
	if err != nil || d.Author != "TEST ONLY invented editor" || d.Synthetic || d.SourceURL != src.URL {
		t.Fatalf("production path fixture: %v %v", d, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedWritingDevelopment(ctx); err == nil {
		t.Fatal("development fixtures accepted into populated production library")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	archive, err := OpenStoppedArchive(ctx, archiveDir)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	dest, _, _ := newLibrary(t, false)
	if err := dest.Migrate(ctx, withEdition, "test"); err != nil {
		t.Fatal(err)
	}
	plan, err := dest.PrepareReviewTransfer(ctx, archive, run.ID, src, withEdition.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Destination.ID == run.ID || plan.Destination.ReportSHA256 == run.ReportSHA256 || plan.Reviewer != "Test-only reviewer" {
		t.Fatal("prior and destination review evidence must remain independent")
	}
	if err := dest.AcceptReviewTransfer(ctx, archive, plan, "Test-only operator", false, src, withEdition.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("transfer without explicit authorization", err)
	}
	inexact := plan
	inexact.Destination.ReportSHA256 = strings.Repeat("0", 64)
	if err := dest.AcceptReviewTransfer(ctx, archive, inexact, "Test-only operator", true, src, withEdition.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("changed destination report accepted", err)
	}
	if err := dest.AcceptReviewTransfer(ctx, archive, plan, "Test-only operator", true, src, withEdition.Hash); err != nil {
		t.Fatal(err)
	}
	if err := dest.PromoteImport(ctx, plan.Destination.ID, src, withEdition.Hash); err != nil {
		t.Fatal(err)
	}
	if err := dest.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	clone := filepath.Join(t.TempDir(), "clone")
	if err := CloneProduction(ctx, archive, clone, withEdition, "test"); err != nil {
		t.Fatal(err)
	}
	duplicate := CloneProduction(ctx, archive, clone, withEdition, "test")
	if duplicate == nil || !strings.Contains(duplicate.Error(), "already exists") {
		t.Fatal(duplicate)
	}
	copied, err := Open(ctx, clone, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	preserved, err := copied.ImportRun(ctx, run.ID)
	if err != nil || preserved.ReportSHA256 != run.ReportSHA256 || preserved.State != "published" {
		t.Fatal("clone failed to retain original approval", err)
	}

}
