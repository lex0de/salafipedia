// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/hadith_security_test.go

package store

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/hadith"
)

func TestHadithAcquisitionAndStagingBoundaries(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, body := parser.Development("en", "1", "")
	path := filepath.Join(t.TempDir(), "original")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"unknown", "deny"} {
		copy := source
		copy.Rights.Permissions = maps.Clone(source.Rights.Permissions)
		copy.Rights.Permissions["fetch"] = value
		if _, err := ingest.Acquire(ctx, s.dir, copy, path, false); !errors.Is(err, ingest.ErrPermission) {
			t.Fatal("unauthorized acquisition", err)
		}
	}
	if _, err := ingest.Acquire(ctx, s.dir, source, "", true); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("unapproved network adapter", err)
	}
	link := filepath.Join(t.TempDir(), "symlink")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := ingest.Acquire(ctx, s.dir, source, link, false); err == nil {
		t.Fatal("symlink accepted")
	}
	copy := source
	spec := *source.Hadith
	copy.Hadith = &spec
	copy.Hadith.SHA256 = strings.Repeat("0", 64)
	if _, err := ingest.Acquire(ctx, s.dir, copy, path, false); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("hash mismatch accepted", err)
	}
	a, err := ingest.Acquire(ctx, s.dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(ctx, r.Hash, source, a, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC reviewer", true, true, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("dry run approved", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.StageImport(cancelled, r.Hash, source, a, false); err == nil {
		t.Fatal("cancelled import staged")
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM import_runs WHERE state='published'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("staging published content", count, err)
	}
	if _, err := ingest.OpenArtifact(s.dir, ingest.Artifact{SHA256: a.SHA256, Bytes: a.Bytes, Path: "../outside"}); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("unsafe artifact path", err)
	}
}
func TestHadithWrongRelationshipRollback(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, run := stageHadithTest(t, s, r, "ar", "1", "")
	publishHadithTest(t, s, r, source, run)
	doc, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	english, body := parser.Development("en", "1", doc.Document.Version)
	// The artifact explicitly claims Muslim; its target belongs to Bukhari.
	var lines []json.RawMessage
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		lines = append(lines, json.RawMessage(line))
	}
	var header map[string]any
	if err := json.Unmarshal(lines[0], &header); err != nil {
		t.Fatal(err)
	}
	header["collection_id"] = "muslim"
	lines[0], _ = json.Marshal(header)
	var rewritten strings.Builder
	for _, line := range lines {
		rewritten.Write(line)
		rewritten.WriteByte('\n')
	}
	body = []byte(rewritten.String())
	english.Hadith.CollectionID = "muslim"
	english.Hadith.SHA256 = ingest.Hash(body)
	english.Hadith.Bytes = int64(len(body))
	path := filepath.Join(t.TempDir(), "wrong-mapping.jsonl")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(ctx, s.dir, english, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run2, err := s.StageImport(ctx, r.Hash, english, a, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run2.ID, run2.ReportSHA256, "SYNTHETIC reviewer", true, true, english, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run2.ID, english, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("wrong bilingual ownership", err)
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM hadith_entries WHERE edition_id=?`, english.Hadith.EditionID).Scan(&count); err != nil || count != 0 {
		t.Fatal("partial publication survived rollback", count, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal("rollback FTS consistency", err)
	}
}

func TestDevelopmentRefusesPendingProductionReview(t *testing.T) {
	s, _, _ := newLibrary(t, false)
	if _, err := s.db.Exec(query("import-insert"), "pending-production", "tanzil-uthmani-hafs", "tanzil-uthmani-hafs", "1.1", strings.Repeat("0", 64), 1, "quran-v3", strings.Repeat("1", 64), "{}", "2026-12-01T00:00:00Z", false); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedHadithDevelopment(context.Background()); err == nil {
		t.Fatal("pending production database converted to development")
	}
	dev, _, _, err := s.State(context.Background())
	if err != nil || dev {
		t.Fatal("development marker modified", dev, err)
	}
}

func TestHadithGradingEditionPreservation(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, body := parser.Development("en", "1", "")
	body = []byte(strings.Replace(string(body), `"work":"SYNTHETIC test register"`, `"work":"SYNTHETIC test register","grading_edition":"SYNTHETIC printing 2"`, 1))
	source.Hadith.SHA256 = ingest.Hash(body)
	source.Hadith.Bytes = int64(len(body))
	path := filepath.Join(t.TempDir(), "synthetic-grading-edition.jsonl")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(ctx, s.dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(ctx, r.Hash, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, source, run)
	reader, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range reader.Components {
		found = found || c.GradingEdition == "SYNTHETIC printing 2"
	}
	if !found {
		t.Fatal("grading work edition omitted")
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}
