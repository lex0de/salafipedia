// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/withdrawal.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// LedgerBinding is the database's minimum accepted ledger checkpoint.
type LedgerBinding struct {
	Identity, Path, Library string
	Sequence                int
	Head                    string
}

func (s *Store) ledgerBinding(ctx context.Context) (LedgerBinding, error) {
	var b LedgerBinding
	var present bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='operation_state')").Scan(&present)
	if err != nil || !present {
		return b, err
	}
	err = s.db.QueryRowContext(ctx, "SELECT ledger_id,ledger_path,library_path,sequence,head FROM operation_state WHERE id=1").Scan(&b.Identity, &b.Path, &b.Library, &b.Sequence, &b.Head)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return b, err
}

func (s *Store) checkLedger(ctx context.Context, b LedgerBinding, h *ledgerHandle, pendingOK bool) error {
	if b.Identity != h.data.Identity || !h.data.prefix(b.Sequence, b.Head) {
		return fmt.Errorf("%w: trusted withdrawal ledger is older, divergent or from a different library", ErrIntegrity)
	}
	development, _, _, err := s.State(ctx)
	if err != nil {
		return err
	}
	if development != h.data.Development {
		return fmt.Errorf("%w: production and development ledgers are not interchangeable", ErrIntegrity)
	}
	if b.Sequence != len(h.data.Entries) && !pendingOK {
		return fmt.Errorf("%w: withdrawal ledger is ahead of this snapshot; run maintenance recover with the trusted head before serving", ErrIntegrity)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT sequence,hash,source_id,edition_id,release_id,kind,retention,event FROM withdrawal_entries ORDER BY sequence")
	if err != nil {
		return err
	}
	n := 0
	for rows.Next() {
		var w Withdrawal
		var raw string
		if err := rows.Scan(&w.Sequence, &w.Hash, &w.Source, &w.Edition, &w.Release, &w.Kind, &w.Retention, &raw); err != nil {
			return errors.Join(err, rows.Close())
		}
		n++
		if n > b.Sequence {
			return errors.Join(fmt.Errorf("%w: withdrawal rows ahead of database checkpoint", ErrIntegrity), rows.Close())
		}
		want := h.data.Entries[n-1]
		if w.Sequence != want.Sequence || w.Hash != want.Hash || w.Source != want.Source || w.Edition != want.Edition ||
			w.Release != want.Release || w.Kind != want.Kind || w.Retention != want.Retention || raw != mustJSON(want) {
			return errors.Join(fmt.Errorf("%w: applied withdrawal differs from trusted history", ErrIntegrity), rows.Close())
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if n != b.Sequence {
		return fmt.Errorf("%w: incomplete applied withdrawal history", ErrIntegrity)
	}
	return s.checkWithdrawalMask(ctx)
}

func (s *Store) checkWithdrawalMask(ctx context.Context) error {
	var invalid bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(
	SELECT 1 FROM withdrawal_entries w JOIN sources s ON s.id=w.source_id
	WHERE w.edition_id='' AND (s.enabled<>0 OR s.status<>'rejected')
	UNION ALL SELECT 1 FROM withdrawal_entries w JOIN edition_releases r ON r.source_id=w.source_id
	WHERE w.edition_id IN ('',r.edition_id) AND w.release_id IN ('',r.id) AND r.state<>'withdrawn'
	UNION ALL SELECT 1 FROM edition_releases r JOIN artifacts a ON a.revision_id=r.revision_id
	WHERE r.state<>'withdrawn' AND a.sha256 IN(SELECT hash FROM restricted_artifact_hashes))`).Scan(&invalid)
	if invalid {
		return fmt.Errorf("%w: withdrawal visibility state is inconsistent", ErrIntegrity)
	}
	return err
}

func (s *Store) bindExistingLedger(ctx context.Context) error {
	b, err := s.ledgerBinding(ctx)
	if err != nil || b.Identity == "" {
		return err
	}
	if b.Library != s.dir {
		return fmt.Errorf("%w: library is bound to %s; restore to relocate a snapshot", ErrIntegrity, b.Library)
	}
	if err := separateDirectory(s.dir, b.Path); err != nil {
		return err
	}
	h, err := openLedger(ctx, b.Path, false)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrIntegrity, err)
	}
	if err := s.checkLedger(ctx, b, h, false); err != nil {
		return errors.Join(err, h.close())
	}
	s.ledger = h
	return nil
}

// RequireOperationalLineage blocks untracked production recovery and legacy serving.
func (s *Store) RequireOperationalLineage(ctx context.Context) error {
	if s.ledger != nil {
		return nil
	}
	version, err := s.history(ctx)
	if err != nil || version == 0 {
		return err
	}
	var occupied bool
	stmt := "SELECT EXISTS(SELECT 1 FROM documents)"
	if version >= 2 {
		stmt += " OR EXISTS(SELECT 1 FROM import_runs)"
	}
	if err := s.db.QueryRowContext(ctx, stmt).Scan(&occupied); err != nil {
		return err
	}
	development, _, _, err := s.State(ctx)
	if err != nil {
		return err
	}
	if occupied && !development {
		return fmt.Errorf("%w: production lineage is unbound; adopt the verified live predecessor or use restore with its trusted current withdrawal ledger", ErrIntegrity)
	}
	return nil
}

// AdoptOperations binds a verified live predecessor to its first operator-controlled ledger.
// An existing genesis can only be reused with its exact independent head.
func (s *Store) AdoptOperations(ctx context.Context, registry *catalog.Registry, version, path, actor, resumeHead string) error {
	if !s.write || !validActor(actor, 160) {
		return ingest.ErrPermission
	}
	if err := separateDirectory(s.dir, path); err != nil {
		return err
	}
	b, err := s.ledgerBinding(ctx)
	if err != nil {
		return err
	}
	if b.Identity != "" {
		return fmt.Errorf("this library is already bound; use maintenance recover if its checkpoint is behind")
	}
	development, _, _, err := s.State(ctx)
	if err != nil {
		return err
	}
	if _, err := s.backupMaterials(ctx, registry, WithdrawalLedger{}); err != nil {
		return err
	}
	if err := s.Migrate(ctx, registry, version); err != nil {
		return err
	}
	if err := s.Verify(ctx); err != nil {
		return err
	}
	var h *ledgerHandle
	if resumeHead == "" {
		h, err = createLedger(ctx, path, actor, development)
	} else {
		h, err = openLedger(ctx, path, true)
		if err == nil && (len(h.data.Entries) != 0 || !h.data.prefix(0, resumeHead) || h.data.Development != development || h.data.Authority != actor) {
			err = errors.Join(fmt.Errorf("%w: genesis and authorized operator do not match", ErrIntegrity), h.close())
		}
	}
	if err != nil {
		return err
	}
	defer h.close()
	_, head := h.data.Head()
	_, err = s.db.ExecContext(ctx, "INSERT INTO operation_state VALUES(1,?,?,?,0,?)", h.data.Identity, path, s.dir, head)
	return err
}

// RecoverOperations reapplies the trusted restrictive suffix in one database transaction.
func (s *Store) RecoverOperations(ctx context.Context, path, head string) error {
	head, err := parseTrustedHead(head)
	if err != nil {
		return err
	}
	b, h, err := s.openOperationalLedger(ctx, path, head, true)
	if err != nil {
		return err
	}
	defer h.close()
	return s.applyLedger(ctx, b, h)
}

func (s *Store) openOperationalLedger(ctx context.Context, path, head string, exclusive bool) (LedgerBinding, *ledgerHandle, error) {
	b, err := s.ledgerBinding(ctx)
	if err != nil {
		return b, nil, err
	}
	if b.Identity == "" {
		return b, nil, fmt.Errorf("%w: no trusted withdrawal ledger bound to library", ErrIntegrity)
	}
	if b.Library != s.dir {
		return b, nil, fmt.Errorf("%w: library is bound to %s; restore to relocate a snapshot", ErrIntegrity, b.Library)
	}
	if path == "" {
		path = b.Path
	}
	if err := separateDirectory(s.dir, path); err != nil {
		return b, nil, err
	}
	h, err := openLedger(ctx, path, exclusive)
	if err != nil {
		return b, nil, fmt.Errorf("%w: %w", ErrIntegrity, err)
	}
	if head != "" && !h.data.prefix(len(h.data.Entries), head) {
		return b, nil, errors.Join(trustedHeadMismatch(h.data, head), h.close())
	}
	if err := s.checkLedger(ctx, b, h, true); err != nil {
		return b, nil, errors.Join(err, h.close())
	}
	return b, h, nil
}

func (s *Store) applyLedger(ctx context.Context, b LedgerBinding, h *ledgerHandle) error {
	if !s.write {
		return ingest.ErrPermission
	}
	sequence, head := h.data.Head()
	if sequence == b.Sequence && h.path == b.Path {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, w := range h.data.Entries[b.Sequence:] {
		if _, err := tx.ExecContext(ctx, "INSERT INTO withdrawal_entries VALUES(?,?,?,?,?,?,?,?)", w.Sequence, w.Hash, w.Source, w.Edition, w.Release, w.Kind, w.Retention, mustJSON(w)); err != nil {
			return err
		}
		if w.Edition == "" {
			if _, err := tx.ExecContext(ctx, "UPDATE sources SET enabled=0,status='rejected' WHERE id=?", w.Source); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE edition_releases SET state='withdrawn'
		WHERE source_id=? AND ? IN('',edition_id) AND ? IN('',id) AND state<>'withdrawn'`, w.Source, w.Edition, w.Release); err != nil {
			return err
		}
	}
	if sequence != b.Sequence {
		if _, err := tx.ExecContext(ctx, `UPDATE edition_releases SET state='withdrawn' WHERE state<>'withdrawn'
		AND revision_id IN(SELECT revision_id FROM artifacts WHERE sha256 IN(SELECT hash FROM restricted_artifact_hashes))`); err != nil {
			return err
		}
		if err := rebuild(ctx, tx); err != nil {
			return fmt.Errorf("withdrawal persisted; projection transaction rolled back; run maintenance recover: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE operation_state SET ledger_path=?,sequence=?,head=? WHERE id=1", h.path, sequence, head); err != nil {
		return err
	}
	return tx.Commit()
}

// Withdraw commits the independent ledger first, then atomically updates all SQL visibility.
func (s *Store) Withdraw(ctx context.Context, request Withdrawal) (Withdrawal, error) {
	if !s.write || !validActor(request.Actor, 160) {
		return request, ingest.ErrPermission
	}
	b, h, err := s.openOperationalLedger(ctx, "", "", true)
	if err != nil {
		return request, err
	}
	defer h.close()
	if len(h.data.Entries) != b.Sequence {
		return request, fmt.Errorf("%w: recover the pending withdrawal before authorizing another", ErrIntegrity)
	}
	request.Sequence = b.Sequence + 1
	request.Previous = b.Head
	request.Effective = time.Now().UTC().Format(time.RFC3339Nano)
	if !request.valid() {
		return request, fmt.Errorf("invalid withdrawal scope, reason, category, storage decision or operator")
	}
	if err := s.checkWithdrawalScope(ctx, request); err != nil {
		return request, err
	}
	request.Hash = request.digest()
	h.data.Entries = append(h.data.Entries, request)
	if err := h.persist(h.data); err != nil {
		return request, fmt.Errorf("ledger update incomplete; inspect maintenance ledger before retrying: %w", err)
	}
	if err := s.applyLedger(ctx, b, h); err != nil {
		return request, fmt.Errorf("withdrawal revision %d exists; recovery required before serving: %w", request.Sequence, err)
	}
	return request, nil
}

func (s *Store) checkWithdrawalScope(ctx context.Context, w Withdrawal) error {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sources s WHERE id=? AND
	(?='' OR EXISTS(SELECT 1 FROM editions e WHERE e.id=? AND e.source_id=s.id AND
		(?='' OR EXISTS(SELECT 1 FROM edition_releases r WHERE r.id=? AND r.edition_id=e.id)))))`,
		w.Source, w.Edition, w.Edition, w.Release, w.Release).Scan(&exists)
	if err == nil && !exists {
		return fmt.Errorf("unknown source, edition or release ownership")
	}
	return err
}

// ReadWithdrawalLedger returns the local ledger history, even when database recovery is pending.
func ReadWithdrawalLedger(ctx context.Context, path string) (WithdrawalLedger, error) {
	if path == "" {
		return WithdrawalLedger{}, fmt.Errorf("supply the trusted ledger directory with --ledger")
	}
	h, err := openLedger(ctx, path, false)
	if err != nil {
		return WithdrawalLedger{}, err
	}
	return h.data, h.close()
}

// OperationsLedgerPath returns the recorded path without treating it as independently current.
func (s *Store) OperationsLedgerPath(ctx context.Context) (string, error) {
	b, err := s.ledgerBinding(ctx)
	if err == nil && b.Path == "" {
		err = fmt.Errorf("library has no ledger; supply --ledger or adopt the current library")
	}
	return b.Path, err
}
