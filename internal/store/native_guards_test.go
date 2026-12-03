// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/native_guards_test.go

package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestNativeFileGuards(t *testing.T) {
	for _, kind := range []string{"database hard link", "lock hard link", "database symlink", "archive lock FIFO", "public directory", "writers excluded"} {
		t.Run(kind, func(t *testing.T) {
			s, _, dir := newLibrary(t, false)
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			alias := filepath.Join(t.TempDir(), "alias")
			file := filepath.Join(dir, "library.sqlite")
			lock := filepath.Join(dir, "maintenance.lock")
			suspect := file
			var err error
			switch kind {
			case "database hard link":
				err = os.Link(file, alias)
			case "lock hard link":
				suspect = lock
				err = os.Link(lock, alias)
			case "database symlink":
				if err := os.Rename(file, alias); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(alias, file)
			case "archive lock FIFO":
				if err := os.Remove(lock); err != nil {
					t.Fatal(err)
				}
				if err := syscall.Mkfifo(lock, 0600); err != nil {
					t.Fatal(err)
				}
				if archive, err := OpenStoppedArchive(ctx, dir); err == nil {
					archive.Close()
					t.Fatal("archive lock FIFO accepted")
				}
				return
			case "public directory":
				suspect = dir
				err = os.Chmod(dir, 0755)
			case "writers excluded":
				a, err := Open(ctx, dir, false, false)
				if err != nil {
					t.Fatal(err)
				}
				defer a.Close()
				b, err := Open(ctx, dir, false, false)
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				wait, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
				defer cancel()
				c, err := Open(wait, dir, true, false)
				if !errors.Is(err, context.DeadlineExceeded) {
					if c != nil {
						c.Close()
					}
					t.Fatal("writer accepted while readers held shared locks", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := Open(ctx, dir, false, false)
			if err == nil {
				got.Close()
				t.Fatalf("unsafe path accepted: %s", suspect)
			}
		})
	}
}

func TestAvailabilityCacheTracksProviderClock(t *testing.T) {
	s, registry, _ := newLibrary(t, false)
	ctx := t.Context()
	const id = "quranenc-hilali-khan"
	now := time.Now().UTC()
	expiry := now.Truncate(time.Second).Add(3 * time.Second)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO source_checks VALUES(?,?,?,?)
		ON CONFLICT(source_id) DO UPDATE SET version=excluded.version,checked_at=excluded.checked_at,valid_until=excluded.valid_until`,
		id, "1.1.3", now.Format(time.RFC3339), expiry.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	reader := &Store{db: s.db} // Same test-owned database, with reader caching.
	before, err := reader.EvidenceAvailability(ctx, registry)
	if err != nil || before.Provider.State != "expires soon" {
		t.Fatal(before.Provider.State, err)
	}
	key, err := reader.availabilityKey(ctx, registry.Hash)
	if err != nil {
		t.Fatal(err)
	}
	timer := time.NewTimer(time.Until(expiry) + 15*time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	case <-timer.C:
	}
	after, err := reader.EvidenceAvailability(ctx, registry)
	if err != nil || after.Provider.State != "expired" {
		t.Fatal(after.Provider.State, err)
	}
	newKey, err := reader.availabilityKey(ctx, registry.Hash)
	if err != nil || newKey.generation != key.generation || newKey.providers == key.providers {
		t.Fatal("time-based invalidation must work without generation change", err)
	}
}

func TestTrustedHeadDiagnostics(t *testing.T) {
	if _, err := parseTrustedHead("a-unix-user"); !errors.Is(err, ErrIntegrity) || !strings.Contains(err.Error(), "64-character SHA-256 hexadecimal digest") {
		t.Fatal(err)
	}
	lower := strings.Repeat("d", 64)
	if actual, err := parseTrustedHead(strings.ToUpper(lower)); err != nil || actual != lower {
		t.Fatal(actual, err)
	}
}
