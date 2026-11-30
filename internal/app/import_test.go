// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/import_test.go

package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestImportFlagsAndExitCodes(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		valid bool
	}{
		{[]string{"import", "--source", "tanzil-uthmani-hafs", "--file", "local.xml", "--dry-run"}, true},
		{[]string{"import", "--source", "quranenc-hilali-khan", "--network"}, true},
		{[]string{"import", "--source", "x", "--file", "x", "--network"}, false},
		{[]string{"import", "--source", "x"}, false},
		{[]string{"import", "promote", "--run", "abc"}, true},
		{[]string{"import", "approve", "--run", "abc", "--report-sha256", "hash", "--reviewer", "owner", "--attest-reviewed", "--authorize-publication"}, true},
		{[]string{"import", "approve", "--run", "abc", "--report-sha256", "hash"}, false},
		{[]string{"index", "rebuild", "--dry-run"}, false},
		{[]string{"sources", "check", "--source", "x"}, false},
		{[]string{"sources", "check", "--source", "x", "--online"}, true},
	} {
		_, err := parse(tc.args)
		if (err == nil) != tc.valid {
			t.Fatal(tc.args, err)
		}
	}
	dir := filepath.Join(t.TempDir(), "private")
	lookup := func(string) (string, bool) { return "", false }
	run := func(args ...string) int {
		t.Helper()
		var out, errOut bytes.Buffer
		code := Run(context.Background(), append(args, "--data-dir", dir, "--timeout", "10s", "--json"), &out, &errOut, lookup)
		t.Logf("%v: %d %s", args, code, errOut.String())
		return code
	}
	if run("migrate") != 0 {
		t.Fatal("migrate")
	}
	if run("import", "--source", "islamqa-info-links", "--file", "/missing") != 3 {
		t.Fatal("link-only acquisition")
	}
	path := filepath.Join(t.TempDir(), "bad.xml")
	if err := os.WriteFile(path, []byte("<quran/>"), 0600); err != nil {
		t.Fatal(err)
	}
	if run("import", "--source", "tanzil-uthmani-hafs", "--file", path) != 4 {
		t.Fatal("bad hash exit")
	}
	if run("import", "list") != 0 || run("index", "rebuild") != 0 || run("verify") != 0 {
		t.Fatal("empty offline operations")
	}
}
