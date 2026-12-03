// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/operations_test.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/books"
)

func bindTestLibrary(t *testing.T, s *Store, r *catalog.Registry, dir string) string {
	t.Helper()
	path := dir + ".ledger"
	if err := s.AdoptOperations(t.Context(), r, "test", path, "Synthetic test operator", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.bindExistingLedger(t.Context()); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOperationsBackupRestoreAndRevocation(t *testing.T) {
	ctx := t.Context()
	s, r, dir := newLibrary(t, true)
	source, content := parser.Development("ar", "", 6)
	run, err := s.localBookFixture(ctx, source, content, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, source, run)
	choices, err := s.DossierChoices(ctx, "cite-synthetic-arabic", "", "")
	if err != nil || len(choices) != 1 {
		t.Fatal(choices, err)
	}
	d, err := s.SaveDossier(ctx, syntheticDossier(choices[0].Target), false)
	if err != nil {
		t.Fatal(err)
	}
	publishSyntheticDossier(t, s, d)
	path := bindTestLibrary(t, s, r, dir)
	original, err := s.Document(ctx, "synthetic-arabic", "")
	if err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(filepath.Dir(dir), "backup")
	m, err := s.Backup(ctx, r, "test", backup, "synthetic")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Inventory.Artifacts) != 1 || m.Inventory.Published != 1 || m.Inventory.Dossiers != 1 {
		t.Fatal(m.Inventory)
	}
	if _, err := s.Backup(ctx, r, "test", backup, "collision"); err == nil {
		t.Fatal("backup overwrote an existing destination")
	}
	if checked, err := InspectBackup(ctx, backup); err != nil || checked.Identity != m.Identity {
		t.Fatal(checked.Identity, err)
	}
	if same, err := Open(ctx, backup, false, false); !errors.Is(err, ErrIntegrity) {
		if same != nil {
			same.Close()
		}
		t.Fatal("verified backup was directly serviceable", err)
	}
	rawCopy := dir + "-raw-copy"
	if err := os.Mkdir(rawCopy, 0700); err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(filepath.Join(backup, "library.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rawCopy, "library.sqlite"), snapshot, 0600); err != nil {
		t.Fatal(err)
	}
	if same, err := Open(ctx, rawCopy, false, false); !errors.Is(err, ErrIntegrity) {
		if same != nil {
			same.Close()
		}
		t.Fatal("raw database copy bypassed activation", err)
	}
	if _, err := Restore(ctx, r, "test", backup, dir+"-missing", "", "", true); err == nil {
		t.Fatal("restored without independently trusted state")
	}
	if _, err := Restore(ctx, r, "test", backup, dir+"-wrong-mode", path, m.Head, false); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenForOperations(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	w := Withdrawal{Source: "synthetic-open", Kind: "rights-withdrawal", Retention: "allow", Actor: "Synthetic test operator", Reason: "Test existing search and dossier rights"}
	impact, err := s.WithdrawalImpact(ctx, r, w)
	if err != nil || len(impact.DependentDossiers) != 1 || len(impact.Backups) != 1 {
		t.Fatal(impact, err)
	}
	w, err = s.Withdraw(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Restore(ctx, r, "test", backup, dir+"-stale", path, m.Head, true); !errors.Is(err, ErrIntegrity) {
		t.Fatal("old external checkpoint accepted", err)
	}
	if _, err := Restore(ctx, r, "test", backup, dir+"-restored", path, w.Hash, true); err != nil {
		t.Fatal(err)
	}
	got, err := Open(ctx, dir+"-restored", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Close()
	if _, err := got.Document(ctx, original.ID, original.Version); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("withdrawn historical citation body exposed", err)
	}
	var retained string
	if err := got.db.QueryRowContext(ctx, "SELECT original FROM passages WHERE version_id=?", original.Version).Scan(&retained); err != nil || retained != original.Original {
		t.Fatal("original changed", err)
	}
	active, err := got.Dossier(ctx, d.Input.Slug, d.Number, true)
	if err != nil || !active.ReviewRequired || active.CanPrint || len(active.Sections[1]) != 1 || active.Sections[1][0].Quote != "" {
		t.Fatal("dossier dependency survived incorrectly", active.ReviewRequired, err)
	}
	if st, err := got.VerifyIndex(ctx); err != nil || st.Missing != 0 || st.Ineligible != 0 {
		t.Fatal(st, err)
	}
	if _, err := got.db.ExecContext(ctx, "UPDATE sources SET status='approved',enabled=1 WHERE id='synthetic-open'"); err != nil {
		t.Fatal(err)
	}
	if err := got.checkWithdrawalMask(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(ctx, r, "test", backup, dir+"-restored", path, w.Hash, true); err == nil {
		t.Fatal("restore overwrote destination")
	}
}

func TestOperationsInterruptedWithdrawalAndStorageDenial(t *testing.T) {
	ctx := t.Context()
	s, r, dir := newLibrary(t, true)
	path := bindTestLibrary(t, s, r, dir)
	backup := dir + "-before-withdrawal"
	m, err := s.Backup(ctx, r, "test", backup, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenForOperations(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	w := Withdrawal{Source: "synthetic-open", Kind: "permanent-prohibition", Retention: "deny", Actor: "Synthetic test operator", Reason: "Simulated transaction failure after ledger commit"}
	if _, err := s.db.ExecContext(ctx, `CREATE TEMP TRIGGER fail_index BEFORE DELETE ON search_projections
	BEGIN SELECT RAISE(ABORT,'simulated index failure'); END`); err != nil {
		t.Fatal(err)
	}
	w, err = s.Withdraw(ctx, w)
	if err == nil || w.Hash == "" {
		t.Fatal("failed withdrawal did not retain its restrictive entry", err)
	}
	if b, err := s.ledgerBinding(ctx); err != nil || b.Sequence != 0 {
		t.Fatal("failed SQLite transaction advanced state", b, err)
	}
	if _, err := s.Document(ctx, "synthetic-arabic", ""); err != nil {
		t.Fatal("SQL rollback did not preserve the prior committed database", err)
	}
	s.Close()
	if open, err := Open(ctx, dir, false, false); !errors.Is(err, ErrIntegrity) {
		if open != nil {
			open.Close()
		}
		t.Fatal("reader opened with an unresolved restrictive operation", err)
	}
	list, err := RegisteredBackups(ctx, path, r)
	if err != nil || len(list) != 1 || list[0].Identity != m.Identity || list[0].Eligibility != "quarantine: withdrawn storage or unresolved retention" {
		t.Fatal(list, err)
	}
	s, err = OpenForOperations(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecoverOperations(ctx, path, m.Head); !errors.Is(err, ErrIntegrity) {
		t.Fatal("wrong outside checkpoint accepted", err)
	}
	if err := s.RecoverOperations(ctx, path, w.Hash); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Restore(ctx, r, "test", backup, dir+"-blocked", path, w.Hash, true); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("restored prohibited bytes", err)
	}
	if _, err := os.Lstat(dir + "-blocked"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("ineligible restore created destination", err)
	}
	s, err = Open(ctx, dir, true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Backup(ctx, r, "test", dir+"-blocked-backup", ""); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("created another copy of withdrawn material", err)
	}
	if err := s.Maintain(ctx, "vacuum", r); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("vacuum can write a temporary copy of withdrawn material", err)
	}

	n, err := countScalar(ctx, s.db, "SELECT count(*) FROM edition_releases WHERE state<>'withdrawn'")
	if err != nil || n != 0 {
		t.Fatal("other fixture releases share a denied artifact and must be suppressed too", n, err)
	}
}

func TestOperationsCorruptBackupAndLock(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := t.Context()
	path := bindTestLibrary(t, s, r, dir)
	backup := dir + "-backup"
	m, err := s.Backup(ctx, r, "test", backup, "")
	if err != nil {
		t.Fatal(err)
	}
	timeout, cancel := context.WithTimeout(ctx, 35*time.Millisecond)
	defer cancel()
	if another, err := Open(timeout, dir, true, false); !errors.Is(err, context.DeadlineExceeded) {
		if another != nil {
			another.Close()
		}
		t.Fatal("exclusive lock allowed a second writer", err)
	}
	cancelled, cancelNow := context.WithCancel(ctx)
	cancelNow()
	if _, err := s.Backup(cancelled, r, "test", dir+"-cancelled", ""); err == nil {
		t.Fatal("cancelled backup completed")
	}
	if _, err := os.Lstat(dir + "-cancelled"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("cancelled destination exists", err)
	}
	if err := os.Symlink("library.sqlite", filepath.Join(backup, "extra")); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackup(ctx, backup); !errors.Is(err, ErrIntegrity) {
		t.Fatal("unexpected symlink was accepted", err)
	}
	if err := os.Remove(filepath.Join(backup, "extra")); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(cancelled, r, "test", backup, dir+"-cancelled-restore", path, m.Head, true); err == nil {
		t.Fatal("cancelled restore completed")
	}
	if err := os.Truncate(filepath.Join(backup, "library.sqlite"), 512); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackup(ctx, backup); !errors.Is(err, ErrIntegrity) {
		t.Fatal("truncated database was accepted", err)
	}
}

func TestOperationsMaintenanceAndRestoreRegistry(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := t.Context()
	path := bindTestLibrary(t, s, r, dir)
	m, err := s.Backup(ctx, r, "test", dir+"-backup", "")
	if err != nil {
		t.Fatal(err)
	}
	if status, err := s.MaintenanceStatus(ctx, r); err != nil || status.Integrity != "ok" || status.BackupCount != 1 || status.Index == nil {
		t.Fatal(status, err)
	}
	for _, action := range []string{"checkpoint", "optimize", "vacuum"} {
		if err := s.Maintain(ctx, action, r); err != nil {
			t.Fatal(action, err)
		}
	}
	if err := s.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(ctx, r, "test", dir+"-backup", dir+"-restore", path, m.Head, true); err != nil {
		t.Fatal(err)
	}
}

func FuzzOperationsLedger(f *testing.F) {
	f.Add("source", "suspension", "allow", "")
	f.Add("../escape", "permanent-prohibition", "deny", "mutable")
	f.Fuzz(func(t *testing.T, source, kind, retain, invalid string) {
		l := WithdrawalLedger{Format: 1, Identity: ingest.Hash([]byte("synthetic lineage")), Initialized: time.Unix(0, 0).UTC().Format(time.RFC3339), Authority: "Synthetic test operator"}
		_, base := l.Head()
		e := Withdrawal{Sequence: 1, Previous: base, Source: source, Kind: kind, Retention: retain, Actor: "Synthetic test operator", Reason: "Synthetic test", Effective: l.Initialized}
		e.Hash = e.digest()
		l.Entries = []Withdrawal{e}
		if got := validateLedger(l); (got == nil) != e.valid() {
			t.Fatal(got)
		}
		if invalid != "" {
			l.Entries[0].Hash += invalid
			if validateLedger(l) == nil {
				t.Fatal("mutated entry accepted")
			}
		}
	})
}

func TestOperationsReleaseRollback(t *testing.T) {
	ctx := t.Context()
	s, r, dir := newLibrary(t, true)
	source, first := stageHadithTest(t, s, r, "ar", "1", "")
	publishHadithTest(t, s, r, source, first)
	sourceNew, second := stageHadithTest(t, s, r, "ar", "2", "")
	publishHadithTest(t, s, r, sourceNew, second)
	first, _ = s.ImportRun(ctx, first.ID)
	second, _ = s.ImportRun(ctx, second.ID)
	path := bindTestLibrary(t, s, r, dir)
	if err := s.RollbackRelease(ctx, first.EditionID, first.ReleaseID, "Synthetic operator", "Verify exact historical activation"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Releases(ctx, first.EditionID, first.ReleaseID)
	if err != nil || len(rows) != 1 || !rows[0].Active {
		t.Fatal(rows, err)
	}
	if err := s.RollbackRelease(ctx, "synthetic-wrong-edition", first.ReleaseID, "Synthetic operator", "Invalid target"); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("cross-edition release selected", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenForOperations(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.Withdraw(ctx, Withdrawal{
		Source: first.SourceID, Edition: first.EditionID, Release: first.ReleaseID,
		Kind: "source-correction", Retention: "allow", Actor: "Synthetic operator", Reason: "Withdraw one synthetic release",
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = Open(ctx, dir, true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.RollbackRelease(ctx, first.EditionID, first.ReleaseID, "Synthetic operator", "Would bypass withdrawal"); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("withdrawn release reactivated", err)
	}
	if err := s.RollbackRelease(ctx, second.EditionID, second.ReleaseID, "Synthetic operator", "Verified second release"); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	l, err := ReadWithdrawalLedger(ctx, path)
	if _, head := l.Head(); err != nil || head != w.Hash {
		t.Fatal(head, err)
	}
}

func TestOperationsControlledSQLiteFull(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := t.Context()
	bindTestLibrary(t, s, r, dir)
	var count int
	if err := s.db.QueryRowContext(ctx, "PRAGMA page_count").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, fmt.Sprintf("PRAGMA max_page_count=%d", count)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "CREATE TABLE capacity_test AS SELECT zeroblob(8388608) AS bytes"); err == nil || !strings.Contains(err.Error(), "full") {
		t.Fatal("expected controlled SQLITE_FULL", err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal("SQLite failure broke the live library", err)
	}
}

func TestOperationsArtifactSubstitutionAndCurrentGrants(t *testing.T) {
	ctx := t.Context()
	s, r, dir := newLibrary(t, true)
	src, raw := parser.Development("en", "", 4)
	run, err := s.localBookFixture(ctx, src, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, src, run)
	path := bindTestLibrary(t, s, r, dir)
	backup := dir + "-backup"
	m, err := s.Backup(ctx, r, "test", backup, "")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(backup, "artifacts", "sha256", run.ArtifactSHA256)
	archive := filepath.Join(dir, "artifacts", "sha256", run.ArtifactSHA256)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(archive, file); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackup(ctx, backup); !errors.Is(err, ErrIntegrity) {
		t.Fatal("artifact symlink accepted", err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(archive, file); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackup(ctx, backup); !errors.Is(err, ErrIntegrity) {
		t.Fatal("artifact hard link accepted", err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 1
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackup(ctx, backup); !errors.Is(err, ErrIntegrity) {
		t.Fatal("changed same-size artifact accepted", err)
	}
	m.Inventory.Materials = append(m.Inventory.Materials, BackupMaterial{Source: "unknown-real-source", Edition: "fictional-test-edition"})
	if _, err := RestoreAssessment(ctx, m, path, m.Head, r); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("unknown storage grants interpreted as allowed", err)
	}
}

func TestOperationsPinnedSQLiteRemovalCapabilities(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := t.Context()
	var secure int
	if err := s.db.QueryRowContext(ctx, "PRAGMA secure_delete=ON").Scan(&secure); err != nil || secure != 1 {
		t.Fatal(secure, err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE VIRTUAL TABLE temp.erase_probe USING fts5(body);
	INSERT INTO erase_probe(erase_probe,rank) VALUES('secure-delete',1);
	INSERT INTO erase_probe(body) VALUES('synthetic forensic marker');
	DELETE FROM erase_probe;`); err != nil {
		t.Fatal(err)
	}
	n, err := countScalar(ctx, s.db, "SELECT count(*) FROM erase_probe WHERE erase_probe MATCH 'forensic'")
	if n != 0 || err != nil {
		t.Fatal(n, err)
	}
}
