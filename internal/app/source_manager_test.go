// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_manager_test.go

package app

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/store"
)

func TestSourceManagerCoverageAndProposal(t *testing.T) {
	dir := t.TempDir()
	lookup := func(string) (string, bool) { return "", false }
	invoke := func(input string, args ...string) (string, int) {
		var out bytes.Buffer
		code := run(t.Context(), append(args, "--data-dir", filepath.Join(dir, "uninitialized")), strings.NewReader(input), &out, &out, lookup)
		return out.String(), code
	}
	out, code := invoke("work\nal-itiqadat\nexit\n", "sources", "manage")
	if code != 0 || !strings.Contains(out, "openiti-imami-saduq-itiqadat") || strings.Contains(out, "openiti-tawhid-jk006870") {
		t.Fatal(code, out)
	}
	out, code = invoke("", "sources", "inventory", "--work", "quran")
	if code != 0 || strings.Contains(out, "hilali") || strings.Contains(out, "eliyasee") {
		t.Fatal("excluded counterpart recommendation", code, out)
	}
	proposal := filepath.Join(dir, "proposed.json")
	answers := []string{"test-book-lead", "book", "test-book", "Test cataloguing card", "", "Test author", "", "", "", "", "Test provider", "https://example.org/catalogue", "test-card-en", "Unverified edition", "en", "test-1", "pdf", "", ""}
	answers = append(answers, make([]string, 16)...)
	input := strings.Join(append(answers, "write", ""), "\n")
	out, code = invoke(input, "sources", "propose", "--output", proposal)
	if code != 0 || !strings.Contains(out, "Proposal saved") {
		t.Fatal(code, out)
	}
	base, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	r, err := catalog.Load(proposal)
	if err != nil {
		t.Fatal(err)
	}
	s, err := sourceByID(r, "test-book-lead")
	if err != nil || r.Revision != base.Revision+1 || s.CanStage() || s.Rights.Permissions.Allows("store") || s.Verification.Owner {
		t.Fatal(r.Revision, s.Status, err)
	}
	if out, code := invoke(input, "sources", "propose", "--output", proposal); code == 0 || !strings.Contains(out, "file exists") {
		t.Fatal(code, out)
	}
	answers[len(answers)-6] = "allow"
	if out, code := invoke(strings.Join(append(answers, "record", "write", ""), "\n"), "sources", "propose", "--output", filepath.Join(dir, "invalid.json")); code == 0 || !strings.Contains(out, "needs holder evidence") {
		t.Fatal(code, out)
	}
}

func TestProposalInspectsAnExactRegularBookFile(t *testing.T) {
	s, fixture := books.Development("ar", "", 3)
	s.Rights.Attribution = sourceOptional("Synthetic test attribution")
	path := filepath.Join(t.TempDir(), "book.jsonl")
	if err := os.WriteFile(path, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	if err := inspectProposalBook(t.Context(), &s, path); err != nil {
		t.Fatal(err)
	}
	if s.Book.ExpectedRecords != 3 || s.Book.SHA256 != ingest.Hash(fixture) || s.Acquisition.Hash == nil || *s.Acquisition.Hash != s.Book.SHA256 {
		t.Fatal(s.Book)
	}
	link := path + ".link"
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := inspectProposalBook(t.Context(), &s, link); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestSourceManagerBatchKeepsIndependentReviewGates(t *testing.T) {
	ctx := t.Context()
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{DataDir: filepath.Join(t.TempDir(), "development"), Timeout: 30_000_000_000, JSON: true}
	s, err := store.Open(ctx, cfg.DataDir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, r, Version); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	var first, second store.ImportRun
	for _, lang := range []string{"ar", "en"} {
		source, raw := books.Development(lang, "", 3)
		r.Sources = append(r.Sources, source)
		path := filepath.Join(cfg.DataDir, lang+".jsonl")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		run, err := acquireAndStage(ctx, s, cfg.DataDir, r.Hash, source, path, false, false)
		if err != nil {
			t.Fatal(err)
		}
		if lang == "en" {
			second = run
			continue
		}
		first = run
		if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic test reviewer", true, true, source, r.Hash); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	term := terminal{ctx, bufio.NewScanner(strings.NewReader("")), &out}
	o := options{command: "sources publish-batch", source: first.SourceID + "," + second.SourceID}
	if _, err := sourceBatch(ctx, term, cfg, r, o); err == nil || !strings.Contains(err.Error(), "--confirm") {
		t.Fatal(err)
	}
	o.typed = first.SourceID
	if code, err := sourceBatch(ctx, term, cfg, r, o); err != nil || code != 3 || !strings.Contains(out.String(), "published") || !strings.Contains(out.String(), "approved run") {
		t.Fatal(code, err, out.String())
	}
	s, err = managerStore(ctx, cfg, r, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for id, want := range map[string]string{first.ID: "published", second.ID: "awaiting-review"} {
		got, err := s.ImportRun(ctx, id)
		if err != nil || got.State != want {
			t.Fatal(got.State, want, err)
		}
	}
}
