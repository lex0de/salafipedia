// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/dossiers_test.go

package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/dossiers"
)

func TestDossierTerminalDecisions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dev")
	runCommand := func(input string, args ...string) (int, string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		args = append(args, "--data-dir", dir, "--timeout", "20s")
		code := run(t.Context(), args, strings.NewReader(input), &stdout, &stderr, func(string) (string, bool) { return "", false })
		return code, stdout.String() + stderr.String()
	}
	if code, out := runCommand("", "migrate"); code != 0 {
		t.Fatal(out)
	}
	if code, out := runCommand("", "dev", "fixtures", "--confirm-synthetic"); code != 0 {
		t.Fatal(out)
	}
	d, _ := dossiers.Template("tawhid-terminology")
	d.Slug, d.Title, d.Author = "synthetic-terminal-dossier", "Synthetic filing test", "Synthetic editor"
	d.Scope, d.Limitations = "Invented record workflow.", "Development only."
	path := filepath.Join(t.TempDir(), "draft.json")
	raw, _, err := dossiers.Canonical(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		input   string
		args    []string
		want    string
		success bool
	}{
		{"", []string{"dossiers", "create", "--file", path}, "Private draft", true},
		{"", []string{"dossiers", "validate", "--id", d.Slug}, "review requires evidence", false},
		{"", []string{"dossiers", "pick", "--record", "cite-synthetic-arabic", "--json"}, "synthetic-arabic-v1", true},
		{"1\nevidence\ncontext\nSynthetic test choice.\nWhole invented paragraph.\n", []string{"dossiers", "add-evidence", "--id", d.Slug, "--record", "cite-synthetic-arabic"}, "revision 2", true},
		{"", []string{"dossiers", "submit", "--id", d.Slug}, "submit recorded", true},
		{"reviewed\nno\n", []string{"dossiers", "review", "--id", d.Slug}, "cancelled", false},
		{"Synthetic operator\npublish\n", []string{"dossiers", "publish", "--id", d.Slug}, "qualified review", false},
		{"reviewed\nqualified\nSynthetic reviewer\nInvented record workflow review only.\n", []string{"dossiers", "review", "--id", d.Slug}, "reviewed recorded", true},
		{"Synthetic operator\nno\n", []string{"dossiers", "publish", "--id", d.Slug}, "cancelled", false},
		{"Synthetic operator\npublish\n", []string{"dossiers", "publish", "--id", d.Slug}, "publish recorded", true},
		{"", []string{"dossiers", "list", "--json"}, "\"Published\":2", true},
		{"Synthetic operator\nSynthetic withdrawal.\nwithdraw\n", []string{"dossiers", "withdraw", "--id", d.Slug}, "withdraw recorded", true},
	} {
		code, out := runCommand(x.input, x.args...)
		if (code == 0) != x.success || !strings.Contains(out, x.want) {
			t.Fatalf("%v: %d %q", x.args, code, out)
		}
	}
}
