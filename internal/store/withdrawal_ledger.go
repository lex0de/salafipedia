// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/withdrawal_ledger.go

package store

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

const maxLedger = 8 << 20

// Withdrawal records the restriction actually authorized by an operator.
type Withdrawal struct {
	Sequence  int    `json:"sequence"`
	Previous  string `json:"previous"`
	Hash      string `json:"sha256"`
	Source    string `json:"source"`
	Edition   string `json:"edition,omitempty"`
	Release   string `json:"release,omitempty"`
	Kind      string `json:"kind"`
	Retention string `json:"retention"`
	Actor     string `json:"authorized_by"`
	Reason    string `json:"reason"`
	Effective string `json:"effective_utc"`
}

// WithdrawalLedger is a private snapshot of the independently kept restriction history.
type WithdrawalLedger struct {
	Format      int          `json:"format"`
	Identity    string       `json:"identity"`
	Development bool         `json:"development"`
	Initialized string       `json:"initialized_utc"`
	Authority   string       `json:"initialized_by"`
	Entries     []Withdrawal `json:"entries"`
}

type ledgerHandle struct {
	root *os.Root
	lock *os.File
	path string
	data WithdrawalLedger
}

// Head returns the ledger revision and the digest that an operator can retain independently.
func (l WithdrawalLedger) Head() (int, string) {
	if n := len(l.Entries); n > 0 {
		return n, l.Entries[n-1].Hash
	}
	l.Entries = nil
	return 0, ingest.Hash([]byte(mustJSON(l)))
}

func (l WithdrawalLedger) prefix(sequence int, head string) bool {
	if sequence < 0 || sequence > len(l.Entries) {
		return false
	}
	l.Entries = l.Entries[:sequence]
	_, current := l.Head()
	return current == head
}

func (w Withdrawal) digest() string {
	w.Hash = ""
	return ingest.Hash([]byte(mustJSON(w)))
}

func validDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	raw, err := hex.DecodeString(s)
	return err == nil && len(raw) == 32 && strings.ToLower(s) == s
}

func parseTrustedHead(head string) (string, error) {
	head = strings.ToLower(head)
	if !validDigest(head) {
		return "", fmt.Errorf("%w: --head must be a 64-character SHA-256 hexadecimal digest. Supply the independently recorded current ledger head", ErrIntegrity)
	}
	return head, nil
}

func trustedHeadMismatch(ledger WithdrawalLedger, head string) error {
	for sequence := 0; sequence < len(ledger.Entries); sequence++ {
		if ledger.prefix(sequence, head) {
			return fmt.Errorf("%w: trusted head is stale at revision %d. Retrieve the independently recorded current checkpoint", ErrIntegrity, sequence)
		}
	}
	return fmt.Errorf("%w: trusted head does not match the current withdrawal ledger. Check the ledger identity and independent checkpoint", ErrIntegrity)
}

func validActor(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && len(s) <= limit && !strings.ContainsAny(s, "\x00\r\n")
}

func (w Withdrawal) valid() bool {
	_, err := time.Parse(time.RFC3339Nano, w.Effective)
	if err != nil || !catalog.ValidID(w.Source) || (w.Edition != "" && !catalog.ValidID(w.Edition)) ||
		(w.Release != "" && (w.Edition == "" || !catalog.ValidID(w.Release))) ||
		!validActor(w.Actor, 160) || !validActor(w.Reason, 2048) || (w.Retention != "allow" && w.Retention != "deny" && w.Retention != "unknown") {
		return false
	}
	switch w.Kind {
	case "suspension", "rights-withdrawal", "edition-replacement", "source-correction", "permanent-prohibition":
		return true
	}
	return false
}

func readStrictJSON(r io.Reader, limit int64, v any) error {
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > limit {
		return fmt.Errorf("%w: metadata exceeds size limit", ErrIntegrity)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: invalid metadata: %v", ErrIntegrity, err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("%w: trailing metadata", ErrIntegrity)
	}
	return nil
}

func validateLedger(l WithdrawalLedger) error {
	_, err := time.Parse(time.RFC3339Nano, l.Initialized)
	if l.Format != 1 || !validDigest(l.Identity) || err != nil || !validActor(l.Authority, 160) {
		return fmt.Errorf("%w: invalid withdrawal ledger identity or format", ErrIntegrity)
	}
	genesis := l
	genesis.Entries = nil
	_, previous := genesis.Head()
	for index, w := range l.Entries {
		if !w.valid() || w.Sequence != index+1 || w.Previous != previous || w.Hash != w.digest() {
			return fmt.Errorf("%w: invalid withdrawal ledger entry %d", ErrIntegrity, index+1)
		}
		previous = w.Hash
	}
	return nil
}

func openPrivateDirectory(path string) (*os.Root, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("expected a private real directory at %s", path)
	}
	return os.OpenRoot(path)
}

func openPrivateFile(root *os.Root, name string, max int64) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Nlink != 1 || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > max {
		return nil, fmt.Errorf("%w: expected a bounded private regular file at %s", ErrIntegrity, name)
	}
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.Join(fmt.Errorf("%w: file changed while opening %s", ErrIntegrity, name), err, f.Close())
	}
	return f, nil
}

func syncDirectory(root *os.Root, name string) error {
	dir, err := root.Open(name)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func writePrivateJSON(root *os.Root, name string, value any, limit int) error {
	b, err := json.MarshalIndent(value, "", "\t")
	if err != nil {
		return err
	}
	if len(b)+1 > limit {
		return fmt.Errorf("%w: operational metadata exceeds size limit", ErrIntegrity)
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return errors.Join(err, f.Sync(), f.Close())
}

func (h *ledgerHandle) close() error { return errors.Join(h.lock.Close(), h.root.Close()) }

func ledgerLock(ctx context.Context, path string, exclusive, create bool) (*ledgerHandle, error) {
	root, err := openPrivateDirectory(path)
	if err != nil {
		return nil, err
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if create {
		flags = os.O_CREATE | os.O_EXCL | os.O_RDWR | syscall.O_NOFOLLOW
	}
	lock, err := root.OpenFile("ledger.lock", flags, 0600)
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	h := &ledgerHandle{root: root, lock: lock, path: path}
	fi, err := lock.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0077 != 0 || fi.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, errors.Join(fmt.Errorf("%w: invalid withdrawal ledger lock", ErrIntegrity), err, h.close())
	}
	mode := syscall.LOCK_SH
	if exclusive {
		mode = syscall.LOCK_EX
	}
	for {
		err := syscall.Flock(int(lock.Fd()), mode|syscall.LOCK_NB)
		if err == nil {
			return h, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			return nil, errors.Join(err, h.close())
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(fmt.Errorf("withdrawal ledger is locked by another library or operation: %w", ctx.Err()), h.close())
		case <-time.After(25 * time.Millisecond):
		}
	}
}

func openLedger(ctx context.Context, path string, exclusive bool) (*ledgerHandle, error) {
	h, err := ledgerLock(ctx, path, exclusive, false)
	if err != nil {
		return nil, fmt.Errorf("open trusted withdrawal ledger %s: %w", path, err)
	}
	f, err := openPrivateFile(h.root, "ledger.json", maxLedger)
	if err != nil {
		return nil, errors.Join(err, h.close())
	}
	err = errors.Join(readStrictJSON(f, maxLedger, &h.data), f.Close())
	if err == nil {
		err = validateLedger(h.data)
	}
	if err != nil {
		return nil, errors.Join(err, h.close())
	}
	return h, nil
}

func createLedger(ctx context.Context, path, actor string, development bool) (*ledgerHandle, error) {
	if err := os.Mkdir(path, 0700); err != nil {
		return nil, fmt.Errorf("reserve new ledger directory %s: %w", path, err)
	}
	h, err := ledgerLock(ctx, path, true, true)
	if err != nil {
		return nil, err
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return nil, errors.Join(err, h.close())
	}
	h.data = WithdrawalLedger{1, hex.EncodeToString(random), development, time.Now().UTC().Format(time.RFC3339Nano), actor, nil}
	if err := h.persist(h.data); err != nil {
		return nil, errors.Join(err, h.close())
	}
	if err := syncParent(path); err != nil {
		return nil, errors.Join(err, h.close())
	}
	return h, nil
}

func (h *ledgerHandle) persist(l WithdrawalLedger) error {
	_, head := l.Head()
	name := ".ledger-" + head
	if err := writePrivateJSON(h.root, name, l, maxLedger); err != nil {
		return err
	}
	if err := h.root.Rename(name, "ledger.json"); err != nil {
		return err
	}
	return syncDirectory(h.root, ".")
}

func syncParent(path string) error {
	f, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

func separateDirectory(library, ledger string) error {
	if !filepath.IsAbs(ledger) || filepath.Clean(ledger) != ledger || nestedPath(library, ledger) || nestedPath(ledger, library) {
		return fmt.Errorf("the trusted withdrawal ledger must be an absolute directory outside the library")
	}
	// Resolve parents too, so an alias cannot put a ledger inside a replaceable library.
	left, leftErr := filepath.EvalSymlinks(filepath.Dir(library))
	right, rightErr := filepath.EvalSymlinks(filepath.Dir(ledger))
	if leftErr == nil && rightErr == nil {
		left, right = filepath.Join(left, filepath.Base(library)), filepath.Join(right, filepath.Base(ledger))
		if nestedPath(left, right) || nestedPath(right, left) {
			return fmt.Errorf("library and ledger paths resolve to overlapping directories")
		}
	}
	return nil
}

func nestedPath(parent, target string) bool {
	rel, err := filepath.Rel(parent, target)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
