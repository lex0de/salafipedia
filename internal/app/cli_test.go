// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/cli_test.go

package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandTimeoutDefaults(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"serve"}, ""},
		{[]string{"sources", "manage"}, "5m"},
		{[]string{"library", "init", "--data-dir", "/tmp/unused-synthetic-parser-test"}, "5m"},
		{[]string{"sources", "inventory", "--timeout", "30s"}, "30s"},
		{[]string{"serve", "--timeout", "1s"}, "1s"},
	} {
		o, err := parse(tc.args)
		if err != nil || o.flags["timeout"] != tc.want {
			t.Fatal(tc.args, o.flags["timeout"], err)
		}
	}
}

func TestCLI(t *testing.T) {
	lookup := func(string) (string, bool) { return "", false }
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"--help"}, 0}, {[]string{"--version"}, 0}, {nil, 2}, {[]string{"import"}, 2}, {[]string{"serve", "--unknown"}, 2}, {[]string{"sources", "verify"}, 2}, {[]string{"sources", "verify", "--source", "missing"}, 2}, {[]string{"sources", "verify", "--source", "islamqa-info-links", "--json"}, 3}, {[]string{"sources", "list", "--json"}, 0}, {[]string{"dev", "fixtures", "--confirm-synthetic"}, 2}, {[]string{"migrate", "--source", "x"}, 2}, {[]string{"serve", "--listen", "bad"}, 2},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, errOut bytes.Buffer
			isolated := filepath.Join(t.TempDir(), "unused")
			isolatedLookup := func(key string) (string, bool) {
				if key == "SHIAPEDIA_DATA_DIR" {
					return isolated, true
				}
				return "", false
			}
			if code := Run(context.Background(), tc.args, &out, &errOut, isolatedLookup); code != tc.code {
				t.Fatalf("exit %d want %d: %s", code, tc.code, errOut.String())
			}
		})
	}
	dir := filepath.Join(t.TempDir(), "isolated")
	run := func(args ...string) int {
		t.Helper()
		var out, errOut bytes.Buffer
		args = append(args, "--data-dir", dir, "--timeout", "5s")
		code := Run(context.Background(), args, &out, &errOut, lookup)
		if code != 0 {
			t.Log(errOut.String())
		}
		return code
	}
	if code := run("serve"); code != 1 {
		t.Fatal("serve created missing database", code)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("serve created data dir")
	}
	for _, args := range [][]string{{"migrate"}, {"migrate"}, {"verify"}, {"dev", "fixtures", "--confirm-synthetic"}, {"verify"}} {
		if code := run(args...); code != 0 {
			t.Fatal(args, code)
		}
	}
	if code := run("dev", "fixtures", "--confirm-synthetic"); code == 0 {
		t.Fatal("fixtures reseeded")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errOut bytes.Buffer
	if code := Run(canceled, []string{"verify", "--data-dir", dir}, &out, &errOut, lookup); code != 130 {
		t.Fatal("canceled exit", code, errOut.String())
	}
	missing := filepath.Join(t.TempDir(), "must-not-create")
	if code := Run(context.Background(), []string{"migrate", "--data-dir", missing, "--base-url", "javascript:bad"}, &out, &errOut, lookup); code != 2 {
		t.Fatal(code)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("invalid config mutated filesystem")
	}
	invalidManifest := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalidManifest, []byte(`{"schema_version":999}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run(context.Background(), []string{"migrate", "--data-dir", missing, "--manifest", invalidManifest}, &out, &errOut, lookup); code != 4 {
		t.Fatal("manifest integrity exit", code)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("invalid manifest mutated filesystem")
	}
}
