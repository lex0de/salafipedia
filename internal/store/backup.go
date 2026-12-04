// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/backup.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
)

// BackupManifest binds an inventory, snapshot and historical ledger together.
type BackupManifest struct {
	Format      int             `json:"format"`
	Identity    string          `json:"identity"`
	Application string          `json:"application"`
	Created     string          `json:"created_utc"`
	Label       string          `json:"label,omitempty"`
	Database    BackupFile      `json:"database"`
	Ledger      BackupFile      `json:"historical_ledger"`
	LedgerID    string          `json:"ledger_id"`
	Revision    int             `json:"ledger_revision"`
	Head        string          `json:"ledger_head"`
	Restriction string          `json:"storage_restriction"`
	Inventory   BackupInventory `json:"inventory"`
}

type openedBackup struct {
	root     *os.Root
	manifest BackupManifest
	ledger   WithdrawalLedger
}

const backupRestriction = "Private storage only; current storage grants and trusted withdrawals must be rechecked before restoration."
const historicalLedgerName = "evidence/withdrawal-ledger.json"

func (m BackupManifest) digest() string {
	m.Identity = ""
	return ingest.Hash([]byte(mustJSON(m)))
}

func (f BackupFile) valid(max int64) bool {
	return validDigest(f.SHA256) && f.Bytes > 0 && f.Bytes <= max
}

func canonicalChecksums(m BackupManifest, manifestSHA string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s  manifest.json\n%s  library.sqlite\n%s  %s\n", manifestSHA, m.Database.SHA256, m.Ledger.SHA256, historicalLedgerName)
	for _, artifact := range m.Inventory.Artifacts {
		fmt.Fprintf(&out, "%s  artifacts/sha256/%s\n", artifact.SHA256, artifact.SHA256)
	}
	return out.String()
}

func hashPrivateFile(ctx context.Context, root *os.Root, name string, max int64) (BackupFile, error) {
	f, err := openPrivateFile(root, name, max)
	if err != nil {
		return BackupFile{}, err
	}
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(archiveReader{ctx, f}, max+1))
	if size > max {
		err = errors.Join(err, fmt.Errorf("%w: %s exceeded size limit", ErrIntegrity, name))
	}
	return BackupFile{fmt.Sprintf("%x", h.Sum(nil)), size}, errors.Join(err, f.Close())
}

func verifyFile(ctx context.Context, root *os.Root, name string, expected BackupFile) error {
	actual, err := hashPrivateFile(ctx, root, name, expected.Bytes)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("%w: %s checksum or size mismatch", ErrIntegrity, name)
	}
	return nil
}

func (s *Store) checkpoint(ctx context.Context) error {
	var busy, frames, written int
	if err := s.db.QueryRowContext(ctx, query("wal-checkpoint")).Scan(&busy, &frames, &written); err != nil {
		return fmt.Errorf("SQLite checkpoint: %w", err)
	}
	if busy != 0 || frames != written {
		return fmt.Errorf("WAL checkpoint is busy; stop every process using the library")
	}
	return nil
}

func operationDestination(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("destination is required")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("destination already exists: %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return path, nil
}

func finishDirectory(temp, dest string) error {
	// Reserve the exact name with mkdir so simultaneous Shiapedia operations
	// never replace another destination. The empty reservation is not serviceable.
	if err := os.Mkdir(dest, 0700); err != nil {
		return fmt.Errorf("reserve new destination %s: %w", dest, err)
	}
	// os.Rename rejects existing directories before issuing rename on Unix.
	// Replace just the empty reservation made above with the verified directory.
	if err := syscall.Rename(temp, dest); err != nil {
		return errors.Join(fmt.Errorf("finalize destination %s: %w", dest, err), os.Remove(dest))
	}
	return syncParent(dest)
}

func newOperationDirectory(destination string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return "", err
	}
	path, err := os.MkdirTemp(filepath.Dir(destination), "."+filepath.Base(destination)+".incomplete-")
	if err != nil {
		return "", err
	}
	return path, nil
}

func writePrivateText(root *os.Root, name, text string) error {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, text)
	return errors.Join(err, f.Sync(), f.Close())
}

// Backup creates a hash-verified, private, stopped-library snapshot.
func (s *Store) Backup(ctx context.Context, registry *catalog.Registry, application, path, label string) (BackupManifest, error) {
	var m BackupManifest
	if !s.write || s.ledger == nil {
		return m, fmt.Errorf("%w: a stopped, ledger-bound library is required; run maintenance adopt for the current predecessor", ingest.ErrPermission)
	}
	dest, err := operationDestination(path)
	if err != nil {
		return m, err
	}
	for _, parent := range []string{s.dir, s.ledger.path} {
		if err := separateDirectory(parent, dest); err != nil {
			return m, fmt.Errorf("backup destination must be outside the active library and ledger: %w", err)
		}
	}
	if len(label) > 160 || (label != "" && !validActor(label, 160)) {
		return m, fmt.Errorf("invalid backup label")
	}
	if err := s.CheckRegistry(ctx, registry); err != nil {
		return m, err
	}
	if err := s.Verify(ctx); err != nil {
		return m, err
	}
	m.Inventory, err = s.backupMaterials(ctx, registry, s.ledger.data)
	if err != nil {
		return m, err
	}
	if err := s.checkpoint(ctx); err != nil {
		return m, err
	}
	m.Format, m.Application, m.Created, m.Label = 1, application, time.Now().UTC().Format(time.RFC3339Nano), label
	m.Restriction, m.LedgerID = backupRestriction, s.ledger.data.Identity
	m.Revision, m.Head = s.ledger.data.Head()
	if err := s.writeBackup(ctx, dest, &m); err != nil {
		return m, err
	}
	if err := s.ledger.registerBackup(dest, m); err != nil {
		return m, fmt.Errorf("backup verified at %s; inventory registration failed: %w", dest, err)
	}
	return m, nil
}

func (s *Store) writeBackup(ctx context.Context, dest string, m *BackupManifest) error {
	temp, err := newOperationDirectory(dest)
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	root, err := openPrivateDirectory(temp)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, dir := range []string{"artifacts/sha256", "evidence"} {
		if err := root.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	m.Database, err = hashPrivateFile(ctx, s.root, "library.sqlite", maxDatabaseSize)
	if err != nil {
		return err
	}
	if err := copyBackupFile(ctx, s.root, root, "library.sqlite", m.Database); err != nil {
		return err
	}
	for _, artifact := range m.Inventory.Artifacts {
		name := "artifacts/sha256/" + artifact.SHA256
		if err := copyBackupFile(ctx, s.root, root, name, artifact); err != nil {
			return fmt.Errorf("backup artifact %s: %w", artifact.SHA256, err)
		}
	}
	if err := writePrivateJSON(root, historicalLedgerName, s.ledger.data, maxLedger); err != nil {
		return err
	}
	m.Ledger, err = hashPrivateFile(ctx, root, historicalLedgerName, maxLedger)
	if err != nil {
		return err
	}
	m.Identity = m.digest()
	if err := writePrivateJSON(root, "manifest.json", m, maxBackupMeta); err != nil {
		return err
	}
	manifestFile, err := hashPrivateFile(ctx, root, "manifest.json", maxBackupMeta)
	if err != nil {
		return err
	}
	if err := writePrivateText(root, "checksums.sha256", canonicalChecksums(*m, manifestFile.SHA256)); err != nil {
		return err
	}
	if _, err := InspectBackup(ctx, temp); err != nil {
		return err
	}
	for _, path := range []string{"artifacts/sha256", "artifacts", "evidence", "."} {
		if err := syncDirectory(root, path); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return finishDirectory(temp, dest)
}

func copyBackupFile(ctx context.Context, from, to *os.Root, path string, expected BackupFile) error {
	f, err := openPrivateFile(from, path, expected.Bytes)
	if err != nil {
		return err
	}
	if err := copyPrivate(ctx, to, path, f, expected.SHA256); err != nil {
		return err
	}
	return verifyFile(ctx, to, path, expected)
}

func openBackup(ctx context.Context, path string) (*openedBackup, error) {
	root, err := openPrivateDirectory(path)
	if err != nil {
		return nil, err
	}
	b := &openedBackup{root: root}
	if err := b.verifyFiles(ctx); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return b, nil
}

func (b *openedBackup) verifyFiles(ctx context.Context) error {
	m := &b.manifest
	root := b.root
	f, err := openPrivateFile(root, "manifest.json", maxBackupMeta)
	if err != nil {
		return err
	}
	if err := errors.Join(readStrictJSON(f, maxBackupMeta, m), f.Close()); err != nil {
		return err
	}
	_, dateErr := time.Parse(time.RFC3339Nano, m.Created)
	if m.Format != 1 || m.Identity != m.digest() || dateErr != nil || !validActor(m.Application, 128) ||
		!m.Database.valid(maxDatabaseSize) || !m.Ledger.valid(maxLedger) || m.Restriction != backupRestriction ||
		!validDigest(m.Inventory.Registry) || !validDigest(m.Head) || !validDigest(m.LedgerID) {
		return fmt.Errorf("%w: invalid or incompatible backup manifest", ErrIntegrity)
	}
	for i, a := range m.Inventory.Artifacts {
		if !a.valid(maxArtifactSize) || (i > 0 && m.Inventory.Artifacts[i-1].SHA256 >= a.SHA256) {
			return fmt.Errorf("%w: invalid, duplicate or unordered artifact entry", ErrIntegrity)
		}
	}
	if err := b.verifyLayout(); err != nil {
		return err
	}
	for _, named := range []struct {
		path string
		file BackupFile
	}{{"library.sqlite", m.Database}, {historicalLedgerName, m.Ledger}} {
		if err := verifyFile(ctx, root, named.path, named.file); err != nil {
			return err
		}
	}
	for _, artifact := range m.Inventory.Artifacts {
		if err := verifyFile(ctx, root, "artifacts/sha256/"+artifact.SHA256, artifact); err != nil {
			return err
		}
	}
	f, err = openPrivateFile(root, historicalLedgerName, maxLedger)
	if err != nil {
		return err
	}
	if err := errors.Join(readStrictJSON(f, maxLedger, &b.ledger), f.Close()); err != nil {
		return err
	}
	if err := validateLedger(b.ledger); err != nil {
		return err
	}
	seq, head := b.ledger.Head()
	if m.LedgerID != b.ledger.Identity || m.Revision != seq || m.Head != head || m.Inventory.Development != b.ledger.Development {
		return fmt.Errorf("%w: backup and historical ledger disagree", ErrIntegrity)
	}
	manifest, err := hashPrivateFile(ctx, root, "manifest.json", maxBackupMeta)
	if err != nil {
		return err
	}
	checksums := canonicalChecksums(*m, manifest.SHA256)
	got, err := hashPrivateFile(ctx, root, "checksums.sha256", int64(len(checksums)))
	if err != nil {
		return err
	}
	if got.SHA256 != ingest.Hash([]byte(checksums)) {
		return fmt.Errorf("%w: invalid backup checksum list", ErrIntegrity)
	}
	return nil
}

func (b *openedBackup) verifyLayout() error {
	artifacts := make([]string, 0, len(b.manifest.Inventory.Artifacts))
	for _, item := range b.manifest.Inventory.Artifacts {
		artifacts = append(artifacts, item.SHA256)
	}
	for _, layout := range []struct {
		path string
		want []string
	}{{".", []string{"artifacts", "checksums.sha256", "evidence", "library.sqlite", "manifest.json"}},
		{"artifacts", []string{"sha256"}}, {"artifacts/sha256", artifacts}, {"evidence", []string{"withdrawal-ledger.json"}}} {
		info, err := b.root.Lstat(layout.path)
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return fmt.Errorf("%w: unsafe backup directory %s", ErrIntegrity, layout.path)
		}
		f, err := b.root.Open(layout.path)
		if err != nil {
			return err
		}
		entries, err := f.Readdirnames(len(layout.want) + 1)
		err = errors.Join(ignoreEOF(err), f.Close())
		if err != nil {
			return err
		}
		if len(entries) != len(layout.want) {
			return fmt.Errorf("%w: unexpected backup entries under %s", ErrIntegrity, layout.path)
		}
		want := map[string]bool{}
		for _, name := range layout.want {
			want[name] = true
		}
		for _, name := range entries {
			if !want[name] {
				return fmt.Errorf("%w: unexpected backup path %s", ErrIntegrity, name)
			}
		}
	}
	return nil
}

func ignoreEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func (b *openedBackup) verifyDatabase(ctx context.Context, path string) error {
	u := url.URL{Scheme: "file", Path: filepath.Join(path, "library.sqlite"), RawQuery: "mode=ro&immutable=1&_pragma=trusted_schema(0)&_pragma=query_only(1)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	s := Store{db: db, dir: path, root: b.root}
	installed, err := s.history(ctx)
	if err != nil {
		return err
	}
	if installed < 8 || installed != len(b.manifest.Inventory.Schema) {
		return fmt.Errorf("%w: incompatible backup migration history", ErrIntegrity)
	}
	if err := s.verifyContents(ctx); err != nil {
		return err
	}
	h := ledgerHandle{data: b.ledger}
	binding, err := s.ledgerBinding(ctx)
	if err != nil {
		return err
	}
	if err := s.checkLedger(ctx, binding, &h, false); err != nil {
		return err
	}
	registry, err := s.checkedSnapshot(ctx, b.manifest.Inventory.Registry)
	if err != nil {
		return err
	}
	actual, err := s.backupMaterials(ctx, registry, b.ledger)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(actual, b.manifest.Inventory) {
		return fmt.Errorf("%w: backup database inventory differs from its manifest", ErrIntegrity)
	}
	return nil
}

// InspectBackup verifies format, all file hashes and structural database integrity.
func InspectBackup(ctx context.Context, path string) (BackupManifest, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return BackupManifest{}, err
	}
	b, err := openBackup(ctx, path)
	if err != nil {
		return BackupManifest{}, err
	}
	defer b.root.Close()
	return b.manifest, b.verifyDatabase(ctx, path)
}
