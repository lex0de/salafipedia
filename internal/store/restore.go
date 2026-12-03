// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/restore.go

package store

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// BackupRegistration records the last verification and applicable current restrictions.
type BackupRegistration struct {
	Identity, Location, Created, Verified, LedgerID string
	Revision                                        int
	Head                                            string
	Development                                     bool
	Bytes                                           int64
	Materials                                       []BackupMaterial
	Eligibility                                     string
}

func (h *ledgerHandle) registerBackup(path string, m BackupManifest) error {
	if err := h.root.MkdirAll("backups", 0700); err != nil {
		return err
	}
	info, err := h.root.Lstat("backups")
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("%w: invalid backup inventory directory", ErrIntegrity)
	}
	size := m.Database.Bytes + m.Ledger.Bytes
	for _, f := range m.Inventory.Artifacts {
		size += f.Bytes
	}
	entry := BackupRegistration{m.Identity, path, m.Created, time.Now().UTC().Format(time.RFC3339Nano), m.LedgerID, m.Revision, m.Head, m.Inventory.Development, size, m.Inventory.Materials, ""}
	if err := writePrivateJSON(h.root, "backups/"+m.Identity+".json", entry, maxBackupMeta); err != nil {
		return err
	}
	return syncDirectory(h.root, "backups")
}

func restoreEligibility(id string, seq int, head string, dev bool, materials []BackupMaterial, current WithdrawalLedger, registry *catalog.Registry) (string, error) {
	if id != current.Identity || dev != current.Development {
		return "blocked: incorrect ledger identity", fmt.Errorf("%w: the backup belongs to a different withdrawal ledger or library mode", ErrIntegrity)
	}
	if !current.prefix(seq, head) {
		return "blocked: ledger revision differs", fmt.Errorf("%w: the historical checkpoint is missing from the trusted current ledger", ErrIntegrity)
	}
	grants := map[string]bool{}
	known := map[string]bool{}
	for _, src := range registry.Sources {
		grants[src.ID] = src.Rights.Permissions.Allows("store")
		known[src.ID] = true
	}
	restricted := false
	for _, m := range materials {
		if !m.Synthetic && !m.MetadataOnly && !grants[m.Source] {
			return "quarantine: current storage grant is absent", fmt.Errorf("%w: current registry does not permit copying source %s", ingest.ErrPermission, m.Source)
		}
		if m.MetadataOnly && !m.Synthetic && !known[m.Source] {
			restricted = true
		}
		for _, w := range current.Entries {
			if !m.matches(w) {
				continue
			}
			restricted = true
			if w.Retention != "allow" {
				return "quarantine: withdrawn storage or unresolved retention", fmt.Errorf("%w: current withdrawal %d prohibits copying or has unknown retention for %s", ingest.ErrPermission, w.Sequence, m.Source)
			}
		}
	}
	if restricted {
		return "restricted restoration: display withdrawals apply", nil
	}
	return "eligible under current ledger and registry; reverify before restoring", nil
}

// RegisteredBackups lists application-created backups and evaluates current restrictions.
func RegisteredBackups(ctx context.Context, path string, registry *catalog.Registry) ([]BackupRegistration, error) {
	h, err := openLedger(ctx, path, false)
	if err != nil {
		return nil, err
	}
	defer h.close()
	return h.registeredBackups(ctx, registry)
}

func (h *ledgerHandle) registeredBackups(ctx context.Context, registry *catalog.Registry) ([]BackupRegistration, error) {
	info, err := h.root.Lstat("backups")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%w: invalid backup inventory directory", ErrIntegrity)
	}
	dir, err := h.root.Open("backups")
	if err != nil {
		return nil, err
	}
	names, err := dir.Readdirnames(10001)
	err = errors.Join(ignoreEOF(err), dir.Close())
	if err != nil {
		return nil, err
	}
	if len(names) > 10000 {
		return nil, fmt.Errorf("backup inventory exceeds supported record count")
	}
	var out []BackupRegistration
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		id, ok := idFile(name)
		if !ok {
			return nil, fmt.Errorf("%w: unexpected backup inventory filename %s", ErrIntegrity, name)
		}
		f, err := openPrivateFile(h.root, "backups/"+name, maxBackupMeta)
		if err != nil {
			return nil, err
		}
		var b BackupRegistration
		if err := errors.Join(readStrictJSON(f, maxBackupMeta, &b), f.Close()); err != nil {
			return nil, err
		}
		if b.Identity != id || !filepath.IsAbs(b.Location) {
			return nil, fmt.Errorf("%w: invalid backup registration %s", ErrIntegrity, name)
		}
		b.Eligibility, _ = restoreEligibility(b.LedgerID, b.Revision, b.Head, b.Development, b.Materials, h.data, registry)
		if _, err := os.Lstat(b.Location); errors.Is(err, os.ErrNotExist) {
			b.Eligibility += "; registered path currently missing"
		}
		out = append(out, b)
	}
	return out, nil
}

func idFile(name string) (string, bool) {
	if len(name) != 69 || name[64:] != ".json" {
		return "", false
	}
	return name[:64], validDigest(name[:64])
}

// RestoreAssessment evaluates current rights and an independently trusted checkpoint.
func RestoreAssessment(ctx context.Context, m BackupManifest, path, head string, registry *catalog.Registry) (string, error) {
	h, err := trustedLedger(ctx, path, head)
	if err != nil {
		return "blocked: trusted current ledger required", err
	}
	defer h.close()
	return restoreEligibility(m.LedgerID, m.Revision, m.Head, m.Inventory.Development, m.Inventory.Materials, h.data, registry)
}

func trustedLedger(ctx context.Context, path, head string) (*ledgerHandle, error) {
	head, err := parseTrustedHead(head)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, fmt.Errorf("%w: supply the absolute path to the independent current ledger directory", ErrIntegrity)
	}
	h, err := openLedger(ctx, path, false)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIntegrity, err)
	}
	if !h.data.prefix(len(h.data.Entries), head) {
		return nil, errors.Join(trustedHeadMismatch(h.data, head), h.close())
	}
	return h, nil
}

// Restore verifies and activates a snapshot only at a new destination.
func Restore(ctx context.Context, registry *catalog.Registry, version, input, output, path, head string, development bool) (BackupManifest, error) {
	var empty BackupManifest
	if _, err := parseTrustedHead(head); err != nil {
		return empty, err
	}
	dest, err := operationDestination(output)
	if err != nil {
		return empty, err
	}
	input, err = filepath.Abs(input)
	if err != nil {
		return empty, err
	}
	if err := separateDirectory(dest, path); err != nil {
		return empty, err
	}
	if err := separateDirectory(input, path); err != nil {
		return empty, fmt.Errorf("the historical ledger bundled in the backup is not a trusted current ledger: %w", err)
	}
	if err := separateDirectory(input, dest); err != nil {
		return empty, fmt.Errorf("restore destination must be outside the backup directory: %w", err)
	}
	h, err := trustedLedger(ctx, path, head)
	if err != nil {
		return empty, err
	}
	defer h.close()
	b, err := openBackup(ctx, input)
	if err != nil {
		return empty, fmt.Errorf("open backup package %s: %w", input, err)
	}
	defer b.root.Close()
	m := b.manifest
	if m.Inventory.Development != development {
		return m, fmt.Errorf("%w: synthetic backups require explicit --confirm-synthetic and a development ledger", ingest.ErrPermission)
	}
	if _, err := restoreEligibility(m.LedgerID, m.Revision, m.Head, m.Inventory.Development, m.Inventory.Materials, h.data, registry); err != nil {
		return m, err
	}
	if err := b.verifyDatabase(ctx, input); err != nil {
		return m, err
	}
	temp, err := newOperationDirectory(dest)
	if err != nil {
		return m, err
	}
	defer os.RemoveAll(temp)
	if err := b.restoreInto(ctx, registry, version, temp, dest, h); err != nil {
		return m, err
	}
	if err := ctx.Err(); err != nil {
		return m, err
	}
	return m, finishDirectory(temp, dest)
}

func (b *openedBackup) restoreInto(ctx context.Context, registry *catalog.Registry, version, temp, dest string, h *ledgerHandle) (retErr error) {
	root, err := openPrivateDirectory(temp)
	if err != nil {
		return err
	}
	defer func() { retErr = errors.Join(retErr, root.Close()) }()
	if err := root.MkdirAll("artifacts/sha256", 0700); err != nil {
		return err
	}
	if err := copyBackupFile(ctx, b.root, root, "library.sqlite", b.manifest.Database); err != nil {
		return err
	}
	for _, artifact := range b.manifest.Inventory.Artifacts {
		if err := copyBackupFile(ctx, b.root, root, "artifacts/sha256/"+artifact.SHA256, artifact); err != nil {
			return err
		}
	}
	s, err := OpenForOperations(ctx, temp)
	if err != nil {
		return err
	}
	defer func() { retErr = errors.Join(retErr, s.Close()) }()
	binding, err := s.ledgerBinding(ctx)
	if err != nil {
		return err
	}
	if err := s.checkLedger(ctx, binding, h, true); err != nil {
		return err
	}
	if _, err := s.backupMaterials(ctx, registry, h.data); err != nil {
		return err
	}
	if err := s.applyLedger(ctx, binding, h); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE operation_state SET library_path=? WHERE id=1", dest); err != nil {
		return err
	}
	if err := s.migrate(ctx, registry, version, false); err != nil {
		return err
	}
	// The backup cannot attest what the provider issued after it was made.
	// Preserve exact recorded checks as evidence and require an operator refresh.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO restore_provider_rechecks
		SELECT DISTINCT e.source_id,? FROM quran_edition_conventions q JOIN editions e ON e.id=q.edition_id
		WHERE q.requires_current=1 ON CONFLICT(source_id) DO NOTHING`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	// Rotate cursors from either the snapshot or a parallel library.
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	rotation := int64(binary.LittleEndian.Uint64(nonce[:]) & ((1 << 52) - 1))
	if _, err := s.db.ExecContext(ctx, "UPDATE library_state SET generation=? WHERE id=1", rotation); err != nil {
		return err
	}
	if err := s.RebuildIndex(ctx); err != nil {
		return err
	}
	if err := s.CheckRegistry(ctx, registry); err != nil {
		return err
	}
	if err := s.Verify(ctx); err != nil {
		return err
	}
	if err := s.checkpoint(ctx); err != nil {
		return err
	}
	for _, path := range []string{"artifacts/sha256", "artifacts", "."} {
		if err := syncDirectory(root, path); err != nil {
			return err
		}
	}
	return nil
}
