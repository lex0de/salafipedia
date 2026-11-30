// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/qualification/recovery_test.go

package qualification

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestWALRecoveryAfterProcessExit(t *testing.T) {
	db, path, _ := newLibrary(t)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	// A child process is necessary to leave real unclosed SQLite/WAL handles.
	command := exec.CommandContext(ctx, executable, "-test.run=^TestCrashWriter$", "-test.v")
	command.Env = append(os.Environ(), "SALAFIPEDIA_QUAL_CRASH_PATH="+path)
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 23 {
		t.Fatalf("crash writer did not exit as expected: %v\n%s", err, output)
	}
	// CombinedOutput has waited for termination; no child remains running.
	info, err := os.Stat(path + "-wal")
	if err != nil || info.Size() == 0 {
		t.Fatalf("child left no committed WAL: %v", err)
	}
	t.Logf("abrupt child exit confirmed; WAL before recovery=%d bytes", info.Size())
	recovered := mustOpen(t, path)
	if got := search(t, recovered, "walcommitted", false); !reflect.DeepEqual(got, []int{900}) {
		t.Fatalf("committed WAL row lost: %v", got)
	}
	for _, exact := range []bool{false, true} {
		if got := search(t, recovered, "waluncommitted", exact); len(got) != 0 {
			t.Fatalf("uncommitted WAL row visible: %v", got)
		}
	}
	var count int
	if err := recovered.QueryRowContext(t.Context(), "SELECT count(*) FROM documents WHERE id=901").Scan(&count); err != nil || count != 0 {
		t.Fatalf("uncommitted document visible: count=%d error=%v", count, err)
	}
	checkIntegrity(t, recovered)
	checkpoint(t, recovered)
}

func TestCrashWriter(t *testing.T) {
	path := os.Getenv("SALAFIPEDIA_QUAL_CRASH_PATH")
	if path == "" {
		t.Skip("subprocess helper, invoked by TestWALRecoveryAfterProcessExit")
	}
	db, err := openDatabase(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(t.Context(), "PRAGMA wal_autocheckpoint=0"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := insertDocument(t.Context(), tx, fixtureRecord{ID: 900, Original: "walcommitted"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := insertDocument(t.Context(), tx, fixtureRecord{ID: 901, Original: "waluncommitted"}); err != nil {
		t.Fatal(err)
	}
	// Deliberately bypass cleanup to model an abruptly terminated writer.
	os.Exit(23)
}

func checkpoint(t *testing.T, db *sql.DB) {
	t.Helper()
	var busy, frames, copied int
	if err := db.QueryRowContext(t.Context(), "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &copied); err != nil || busy != 0 {
		t.Fatalf("checkpoint: busy=%d frames=%d copied=%d error=%v", busy, frames, copied, err)
	}
}

func copyClosedFile(t *testing.T, source, destination string) [32]byte {
	t.Helper()
	input, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := input.Close(); err != nil {
			t.Error(err)
		}
	}()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := output.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			t.Error(err)
		}
	}()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(output, hash), input); err != nil {
		t.Fatal(err)
	}
	if err := output.Sync(); err != nil {
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
	var digest [32]byte
	copy(digest[:], hash.Sum(nil))
	return digest
}

func TestStoppedBackupAndRestore(t *testing.T) {
	db, path, records := newLibrary(t)
	checkpoint(t, db)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "snapshot.sqlite")
	expectedHash := copyClosedFile(t, path, backup)
	restoredPath := filepath.Join(t.TempDir(), "restored.sqlite")
	if hash := copyClosedFile(t, backup, restoredPath); hash != expectedHash {
		t.Fatal("backup and restored file hashes differ")
	}
	restored := mustOpen(t, restoredPath)
	for _, record := range records {
		var original string
		if err := restored.QueryRowContext(t.Context(), "SELECT original FROM documents WHERE id=?", record.ID).Scan(&original); err != nil {
			t.Fatal(err)
		}
		if sha256.Sum256([]byte(original)) != sha256.Sum256([]byte(record.Original)) {
			t.Fatalf("restored original %d changed", record.ID)
		}
	}
	if got := search(t, restored, "البحث العربي", false); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("restored Arabic FTS: %v", got)
	}
	if got := search(t, restored, "wiping over socks", true); !reflect.DeepEqual(got, []int{3}) {
		t.Fatalf("restored English FTS: %v", got)
	}
	if _, err := restored.ExecContext(t.Context(), "DELETE FROM parents WHERE id=1"); err == nil {
		t.Fatal("restored connection failed to enforce foreign keys")
	}
	checkIntegrity(t, restored)
	t.Logf("closed snapshot SHA-256=%x; originals, FTS and foreign keys verified after restore", expectedHash)
}
