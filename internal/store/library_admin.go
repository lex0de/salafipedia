// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/library_admin.go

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
	"strings"
	"syscall"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// OpenStoppedArchive exclusively locks a checkpointed archive without writing to it.
func OpenStoppedArchive(ctx context.Context, dir string) (*Store, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("archive must be a private real directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{root: root, dir: dir}
	fail := func(err error) (*Store, error) { return nil, errors.Join(err, s.Close()) }
	if err := rejectBackupRoot(root); err != nil {
		return fail(err)
	}
	s.lock, err = root.OpenFile("maintenance.lock", os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return fail(fmt.Errorf("open the existing archive lock: %w", err))
	}
	if fi, err := s.lock.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0077 != 0 {
		return fail(fmt.Errorf("archive lock must be a private regular file"))
	}
	if err := syscall.Flock(int(s.lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fail(fmt.Errorf("archive is busy; stop its services and maintenance commands: %w", err))
	}
	if fi, err := root.Lstat("library.sqlite-wal"); err == nil {
		if !fi.Mode().IsRegular() || fi.Size() != 0 {
			return fail(fmt.Errorf("archive requires a stopped, checkpointed database"))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fail(err)
	}
	fi, err := root.Lstat("library.sqlite")
	if err != nil {
		return fail(err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm()&0077 != 0 {
		return fail(fmt.Errorf("archive database must be a private regular file"))
	}
	u := url.URL{Scheme: "file", Path: dir + "/library.sqlite", RawQuery: "mode=ro&immutable=1&_pragma=trusted_schema(0)&_pragma=query_only(1)"}
	s.db, err = sql.Open("sqlite", u.String())
	if err != nil {
		return fail(err)
	}
	s.db.SetMaxOpenConns(1)
	version, err := s.history(ctx)
	if err != nil {
		return fail(err)
	}
	if version < 2 {
		return fail(fmt.Errorf("archive lacks an import and approval history"))
	}
	if err := s.bindExistingLedger(ctx); err != nil {
		return fail(err)
	}
	return s, nil
}

// CloneProduction initializes an unused path from a stopped, verified production archive.
func CloneProduction(ctx context.Context, from *Store, dest string, registry *catalog.Registry, appVersion string) error {
	if from.ledger != nil {
		return fmt.Errorf("%w: a ledger-bound archive requires verified backup and restore", ingest.ErrPermission)
	}
	development, _, hash, err := from.State(ctx)
	if err != nil {
		return err
	}
	if development {
		return fmt.Errorf("%w: development libraries cannot initialize production", ingest.ErrPermission)
	}
	if _, err := from.checkedSnapshot(ctx, hash); err != nil {
		return err
	}
	rows, err := from.db.QueryContext(ctx, query("backup-artifacts"))
	if err != nil {
		return err
	}
	var artifacts []ingest.Artifact
	for rows.Next() {
		var a ingest.Artifact
		var grant string
		if err := rows.Scan(&a.SHA256, &a.Bytes, &grant); err != nil {
			return errors.Join(err, rows.Close())
		}
		if grant != "allow" {
			return errors.Join(fmt.Errorf("%w: an archive artifact has no affirmative storage grant", ingest.ErrPermission), rows.Close())
		}
		a.Path = "artifacts/sha256/" + a.SHA256
		artifacts = append(artifacts, a)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("production destination already exists: %s; use library status or transfer-review for this library", dest)
		}
		return err
	}
	if err := copyArchive(ctx, from, dest, artifacts, registry, appVersion); err != nil {
		return fmt.Errorf("initialization stopped; inspect the private destination %s before retrying: %w", dest, err)
	}
	return nil
}

func copyArchive(ctx context.Context, from *Store, dest string, artifacts []ingest.Artifact, registry *catalog.Registry, appVersion string) error {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll("artifacts/sha256", 0700); err != nil {
		return err
	}
	db, err := from.root.OpenFile("library.sqlite", os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	if err := copyPrivate(ctx, root, "library.sqlite", db, ""); err != nil {
		return err
	}
	for _, a := range artifacts {
		f, err := ingest.OpenArtifact(from.dir, a)
		if err != nil {
			return err
		}
		if err := copyPrivate(ctx, root, a.Path, f, a.SHA256); err != nil {
			return err
		}
	}
	s, err := Open(ctx, dest, true, false)
	if err != nil {
		return err
	}
	err = s.Migrate(ctx, registry, appVersion)
	if err == nil {
		err = s.Verify(ctx)
	}
	return errors.Join(err, s.Close())
}

func copyPrivate(ctx context.Context, root *os.Root, name string, source *os.File, expected string) error {
	dest, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.Join(err, source.Close())
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(dest, hash), archiveReader{ctx, source})
	if err == nil && expected != "" && fmt.Sprintf("%x", hash.Sum(nil)) != expected {
		err = ingest.ErrIntegrity
	}
	return errors.Join(err, source.Close(), dest.Sync(), dest.Close())
}

type archiveReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r archiveReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(b)
}

func (s *Store) checkedSnapshot(ctx context.Context, digest string) (*catalog.Registry, error) {
	var bytes []byte
	if err := s.db.QueryRowContext(ctx, query("registry-current-snapshot"), digest).Scan(&bytes); err != nil {
		return nil, err
	}
	if ingest.Hash(bytes) != digest {
		return nil, ingest.ErrIntegrity
	}
	return catalog.Parse(bytes)
}

// ReviewTransfer describes previously authorized review evidence and its exact destination.
type ReviewTransfer struct {
	Original, Destination             ImportRun
	Reviewer, ReviewedAt, Attestation string
}

func (s *Store) archivedReview(ctx context.Context, id string, current catalog.Source) (ReviewTransfer, error) {
	var p ReviewTransfer
	if s.ledger != nil {
		if err := s.CheckImportWithdrawal(ctx, current); err != nil {
			return p, err
		}
	}
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return p, err
	}
	if run.Synthetic || (run.State != "approved" && run.State != "published") || !current.Rights.Permissions.Allows("fetch", "store", "index", "display") {
		return p, fmt.Errorf("%w: genuine compatible prior approval and current source grants are required", ingest.ErrPermission)
	}
	development, _, _, err := s.State(ctx)
	if err != nil {
		return p, err
	}
	if development {
		return p, ingest.ErrPermission
	}
	snapshot, err := s.checkedSnapshot(ctx, run.RegistrySHA256)
	if err != nil {
		return p, err
	}
	found := false
	for _, src := range snapshot.Sources {
		if src.ID == current.ID && mustJSON(src) == mustJSON(current) {
			found = true
			break
		}
	}
	if !found {
		return p, fmt.Errorf("%w: original source specification differs", ingest.ErrIntegrity)
	}
	var retained bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
		WHERE s.id=? AND s.synthetic=0 AND s.status IN('approved','conditional') AND g.store='allow' AND g.display='allow')`, current.ID).Scan(&retained)
	if err != nil {
		return p, err
	}
	if !retained {
		return p, fmt.Errorf("%w: archived source rights no longer permit reuse", ingest.ErrPermission)
	}
	if err := s.validateEvidence(ctx, run, current); err != nil {
		return p, err
	}
	p.Original = run
	err = s.db.QueryRowContext(ctx, `SELECT rr.reviewer,rr.reviewed_at,rr.attestation FROM import_reviews rr
	WHERE rr.run_id=? AND rr.report_hash=? AND rr.publication_authorized=1 AND rr.synthetic=0
	AND (?='approved' OR EXISTS(SELECT 1 FROM release_admissions a JOIN edition_releases r ON r.id=a.release_id
	WHERE a.review_id=rr.id AND a.release_id=? AND a.run_id=rr.run_id AND a.synthetic=0 AND r.state='published'))
	ORDER BY rr.id DESC LIMIT 1`, id, run.ReportSHA256, run.State, run.ReleaseID).Scan(&p.Reviewer, &p.ReviewedAt, &p.Attestation)
	if err != nil {
		return p, fmt.Errorf("prior exact approval: %w", err)
	}
	return p, nil
}

// PrepareReviewTransfer reuses or stages an exact artifact and compares both review packages.
func (s *Store) PrepareReviewTransfer(ctx context.Context, from *Store, id string, current catalog.Source, registry string) (ReviewTransfer, error) {
	if err := s.checkImportSource(ctx, current, registry); err != nil {
		return ReviewTransfer{}, err
	}
	p, err := from.archivedReview(ctx, id, current)
	if err != nil {
		return p, err
	}
	a := ingest.Artifact{SHA256: p.Original.ArtifactSHA256, Bytes: p.Original.ArtifactBytes, Path: "artifacts/sha256/" + p.Original.ArtifactSHA256}
	var destination string
	err = s.db.QueryRowContext(ctx, query("import-find-identity"), current.ID, a.SHA256, p.Original.ParserVersion, mustJSON(current)).Scan(&destination)
	if errors.Is(err, sql.ErrNoRows) {
		artifact, err := ingest.Acquire(ctx, s.dir, current, filepath.Join(from.dir, a.Path), false)
		if err != nil {
			return p, err
		}
		p.Destination, err = s.StageImport(ctx, registry, current, artifact, false)
		if err != nil {
			return p, err
		}
	} else if err != nil {
		return p, err
	} else {
		p.Destination, err = s.ImportRun(ctx, destination)
		if err != nil {
			return p, err
		}
	}
	return p, s.compareReviewTransfer(ctx, p, current, registry)
}

func (s *Store) compareReviewTransfer(ctx context.Context, p ReviewTransfer, current catalog.Source, registry string) error {
	d := p.Destination
	if d.ArtifactSHA256 != p.Original.ArtifactSHA256 || d.ArtifactBytes != p.Original.ArtifactBytes || d.EditionID != p.Original.EditionID || d.ParserVersion != p.Original.ParserVersion || d.Version != p.Original.Version || d.FrontMatter != p.Original.FrontMatter {
		return ingest.ErrIntegrity
	}
	if err := s.validateRun(ctx, d, current, registry); err != nil {
		return err
	}
	a, err := decodeReport(p.Original)
	if err != nil {
		return err
	}
	b, err := decodeReport(d)
	if err != nil {
		return err
	}
	if a.DatasetSHA256 == "" || a.DatasetSHA256 != b.DatasetSHA256 || a.FrontMatterSHA256 != b.FrontMatterSHA256 || a.Records != b.Records {
		return fmt.Errorf("%w: parsed edition content differs", ingest.ErrIntegrity)
	}
	return nil
}

// AcceptReviewTransfer binds prior real evidence to the destination report on explicit authorization.
func (s *Store) AcceptReviewTransfer(ctx context.Context, from *Store, p ReviewTransfer, operator string, authorize bool, current catalog.Source, registry string) error {
	if !authorize || strings.TrimSpace(operator) == "" || len(operator) > 160 {
		return ingest.ErrPermission
	}
	fresh, err := from.archivedReview(ctx, p.Original.ID, current)
	if err != nil {
		return err
	}
	d, err := s.ImportRun(ctx, p.Destination.ID)
	if err != nil {
		return err
	}
	if p.Original.ReportSHA256 != fresh.Original.ReportSHA256 || p.Reviewer != fresh.Reviewer || p.ReviewedAt != fresh.ReviewedAt || p.Attestation != fresh.Attestation || p.Destination.ReportSHA256 != d.ReportSHA256 || d.State != "awaiting-review" {
		return fmt.Errorf("%w: approval evidence or destination review state changed", ingest.ErrIntegrity)
	}
	fresh.Destination = d
	if err := s.compareReviewTransfer(ctx, fresh, current, registry); err != nil {
		return err
	}
	report, err := decodeReport(d)
	if err != nil {
		return err
	}
	evidence := struct {
		Method, OriginalRun, OriginalReport, OriginalReviewer, OriginalReviewedAt, OriginalAttestation, Artifact, Parser, Dataset, DestinationReport string
	}{"verified prior review reuse with destination publication authorization", p.Original.ID, p.Original.ReportSHA256, p.Reviewer, p.ReviewedAt, p.Attestation, d.ArtifactSHA256, d.ParserVersion, report.DatasetSHA256, d.ReportSHA256}
	return s.recordReview(ctx, d, operator, mustJSON(evidence))
}

// ImportRetained stages the current exact artifact from a separate private archive.
func (s *Store) ImportRetained(ctx context.Context, from *Store, source catalog.Source, registry string) (ImportRun, error) {
	if err := s.checkImportSource(ctx, source, registry); err != nil {
		return ImportRun{}, err
	}
	if from.ledger != nil {
		if err := from.CheckImportWithdrawal(ctx, source); err != nil {
			return ImportRun{}, err
		}
	}
	development, _, _, err := from.State(ctx)
	if err != nil {
		return ImportRun{}, err
	}
	if development || source.Synthetic() {
		return ImportRun{}, ingest.ErrPermission
	}
	hash, bytes, _ := source.ArtifactPins()
	var allowed bool
	err = from.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM import_runs ir JOIN rights_grants g ON g.source_id=ir.source_id AND g.edition_id IS NULL
	WHERE ir.source_id=? AND ir.artifact_hash=? AND ir.artifact_bytes=? AND ir.synthetic=0 AND g.store='allow')`, source.ID, hash, bytes).Scan(&allowed)
	if err != nil {
		return ImportRun{}, err
	}
	if !allowed {
		return ImportRun{}, fmt.Errorf("%w: archive has no matching retained artifact with an affirmative storage grant", ingest.ErrPermission)
	}
	artifact, err := ingest.Acquire(ctx, s.dir, source, filepath.Join(from.dir, "artifacts/sha256", hash), false)
	if err != nil {
		return ImportRun{}, err
	}
	return s.StageImport(ctx, registry, source, artifact, false)
}
