// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/admin_test.go

package app

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/store"
)

func TestGuidedReview(t *testing.T) {
	ctx := t.Context()
	dir := filepath.Join(t.TempDir(), "development")
	registry, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Migrate(ctx, registry, "test"); err != nil {
		t.Fatal(err)
	}
	if err = s.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	source, raw := books.WritingDevelopment("article", "en", "", 4)
	path := filepath.Join(dir, "synthetic.jsonl")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	artifact, err := ingest.Acquire(ctx, dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	staged, err := s.StageImport(ctx, registry.Hash, source, artifact, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	execute := func(input string, args ...string) (string, int) {
		t.Helper()
		var out, stderr bytes.Buffer
		args = append(args, "--data-dir", dir, "--timeout", "15s")
		code := run(ctx, args, strings.NewReader(input), &out, &stderr, func(string) (string, bool) { return "", false })
		return out.String() + stderr.String(), code
	}
	for _, v := range []struct {
		input, want string
		args        []string
		success     bool
	}{
		{"", "awaiting-review", []string{"review", "list", "--json"}, true},
		{"", "no approval or publication", []string{"review"}, false},
		{"1\nexit\n", "Review closed", []string{"review"}, true},
		{"1\napprove\n\n", "reviewer name is required", []string{"review"}, false},
		{"1\napprove\nSynthetic test reviewer\nreviewed\nno\n", "cancelled", []string{"review"}, false},
		{"", "approval", []string{"review", "publish", "--run", staged.ID, "--authorize-publication"}, false},
		{"", "Record card-2", []string{"review", "inspect", "--source", source.ID, "--position", "2"}, true},
		{"", "original note", []string{"review", "inspect", "--source", source.ID, "--record", "card-1"}, true},
		{"1\napprove\nSynthetic test reviewer\nreviewed\nauthorize\n", "Approval recorded", []string{"review"}, true},
		{"", "published", []string{"review", "publish", "--source", source.ID, "--authorize-publication", "--json"}, true},
	} {
		args := v.args
		out, code := execute(v.input, args...)
		if (code == 0) != v.success || !strings.Contains(out, v.want) || strings.Contains(out, "writingprivatecanary") {
			t.Fatalf("%v => %d %s", args, code, out)
		}
	}
	out, code := execute("", "library", "status", "--json")
	if code != 0 || !strings.Contains(out, "Development\":true") || !strings.Contains(out, "synthetic-writing-article-en") {
		t.Fatalf("status: %d %s", code, out)
	}
}

func TestAdminCancellationAndCollision(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	in, writer := io.Pipe()
	defer in.Close()
	defer writer.Close()
	cancel()
	var out bytes.Buffer
	term := terminal{ctx: ctx, in: bufio.NewScanner(in), out: &out}
	if _, err := term.ask("Select: "); err != context.Canceled {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "production")
	runCLI := func(args ...string) (string, int) {
		var b bytes.Buffer
		args = append(args, "--data-dir", dir, "--timeout", "10s")
		code := Run(t.Context(), args, &b, &b, func(string) (string, bool) { return "", false })
		return b.String(), code
	}
	if out, code := runCLI("library", "init"); code != 0 {
		t.Fatal(out)
	}
	before, err := os.ReadFile(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if out, code := runCLI("library", "init"); code == 0 || !strings.Contains(out, "already exists") {
		t.Fatal(out)
	}
	after, err := os.ReadFile(filepath.Join(dir, "library.sqlite"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("collision changed database", err)
	}
}

func TestIslamQABodyDeniedBeforeAcquisition(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "production")
	lookup := func(string) (string, bool) { return "", false }
	var out bytes.Buffer
	// Race instrumentation on a shared runner can exceed the ordinary query
	// deadline while initializing all migrations. This is fixture setup, not
	// the acquisition-denial operation being asserted below.
	if code := Run(t.Context(), []string{"library", "init", "--data-dir", dir, "--timeout", "30s"}, &out, &out, lookup); code != 0 {
		t.Fatal(out.String())
	}
	for _, plan := range [][]string{{"--file", filepath.Join(dir, "does-not-exist.jsonl")}, {"--network"}} {
		out.Reset()
		args := append([]string{"import", "--data-dir", dir, "--source", "islamqa-info-links"}, plan...)
		code := Run(t.Context(), args, &out, &out, lookup)
		if code != 3 || !strings.Contains(out.String(), "permission_blocked") {
			t.Fatalf("expected denial before file access or provider request, got %d %s", code, out.String())
		}
	}
}
