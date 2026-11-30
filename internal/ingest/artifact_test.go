// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/artifact_test.go

package ingest

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
)

func TestNetworkAndFilesystemBoundaries(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "192.0.2.1", "198.18.0.1", "::1", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "2001:db8::1"} {
		if publicIP(netip.MustParseAddr(address)) {
			t.Fatal("nonpublic address", address)
		}
	}
	registry, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	source := registry.Sources[0]
	source.Quran.URL = "https://tanzil.net.attacker.invalid/export"
	if _, err := ProviderURL(source); !errors.Is(err, ErrPermission) {
		t.Fatal("unreviewed URL", err)
	}
	client := Client("tanzil.net")
	defer client.CloseIdleConnections()
	if err := client.CheckRedirect(&http.Request{}, nil); !errors.Is(err, ErrPermission) {
		t.Fatal("redirect permitted", err)
	}
	if _, err := OpenArtifact(t.TempDir(), Artifact{SHA256: strings.Repeat("a", 64), Path: "../../outside"}); !errors.Is(err, ErrIntegrity) {
		t.Fatal("artifact traversal", err)
	}
	d := ingesttest.Build(t, "translation", "1")
	fifo := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(context.Background(), t.TempDir(), d.Source, fifo, false); err == nil {
		t.Fatal("FIFO accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Acquire(ctx, t.TempDir(), d.Source, d.Write(t), false); !errors.Is(err, context.Canceled) {
		t.Fatal("acquisition cancellation", err)
	}
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "staging")); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(context.Background(), dir, d.Source, d.Write(t), false); err == nil {
		t.Fatal("staging symlink escape")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) > 0 {
		t.Fatal("escaped staging write", err)
	}
}
