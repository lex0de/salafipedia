// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/operations_test.go

package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOperationalCommands(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "dev")
	archive := filepath.Join(parent, "snapshot")
	ledger := dir + ".operations"
	runCLI := func(input string, args ...string) (int, string, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		args = append(args, "--data-dir", dir, "--timeout", "10s")
		code := run(t.Context(), args, strings.NewReader(input), &out, &stderr, func(string) (string, bool) { return "", false })
		return code, out.String(), stderr.String()
	}
	for _, args := range [][]string{{"migrate"}, {"dev", "fixtures", "--confirm-synthetic"}} {
		if code, _, stderr := runCLI("", args...); code != 0 {
			t.Fatal(args, stderr)
		}
	}
	if code, _, stderr := runCLI("Synthetic reviewer\nwrong-name\n", "maintenance", "adopt"); code == 0 {
		t.Fatal("incorrect confirmation was accepted", stderr)
	}
	if _, err := os.Lstat(ledger); !os.IsNotExist(err) {
		t.Fatal("cancelled adoption left a ledger", err)
	}
	if code, _, stderr := runCLI("Synthetic operator\ndev\n", "maintenance", "adopt"); code != 0 {
		t.Fatal(stderr)
	}
	code, jsonLedger, stderr := runCLI("", "maintenance", "ledger", "--json")
	var info struct{ Head string }
	if code != 0 || json.Unmarshal([]byte(jsonLedger), &info) != nil || len(info.Head) != 64 {
		t.Fatal(code, jsonLedger, stderr)
	}
	if code, _, stderr := runCLI("", "backup", "--output", archive, "--json"); code != 0 {
		t.Fatal(stderr)
	}
	if code, out, stderr := runCLI("", "backup", "verify", "--file", archive, "--json"); code != 0 || !strings.Contains(out, "not assessed") {
		t.Fatal(out, stderr)
	}
	if code, _, stderr := runCLI("", "library", "init", "--from", archive); code == 0 || !strings.Contains(stderr, "already exists") {
		t.Fatal(stderr)
	}
	var out, errOut bytes.Buffer
	if code := Run(t.Context(), []string{"library", "init", "--data-dir", filepath.Join(parent, "unsafe-clone"), "--from", dir}, &out, &errOut, nilLookup); code == 0 || !strings.Contains(errOut.String(), "current trusted withdrawal ledger") {
		t.Fatal(code, out.String(), errOut.String())
	}
	if code, out, stderr := runCLI("", "sources", "purge", "--source", "synthetic-open", "--dry-run", "--json"); code != 0 || !strings.Contains(out, "SharedArtifacts") {
		t.Fatal(out, stderr)
	}
	if code, _, stderr := runCLI("", "sources", "purge", "--source", "synthetic-open", "--confirm", "synthetic-open"); code != 3 || !strings.Contains(stderr, "physical purge is unavailable") {
		t.Fatal(stderr)
	}
	if code, _, _ := runCLI("", "sources", "withdraw", "--source", "synthetic-open", "--kind", "suspension", "--retention", "allow", "--actor", "Synthetic operator", "--reason", "Engineering trial", "--confirm", "wrong", "--json"); code != 3 {
		t.Fatal("incorrect withdrawal confirmation did not get permission denial", code)
	}
	if code, _, _ := runCLI("", "restore", "--file", archive, "--ledger", ledger); code != 2 {
		t.Fatal("restore accepted missing head", code)
	}
}

func nilLookup(string) (string, bool) { return "", false }
