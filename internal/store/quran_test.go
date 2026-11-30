// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/quran_test.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
	"github.com/lex0de/salafipedia/internal/search"
)

func stageFixture(t testing.TB, s *Store, r *catalog.Registry, d ingesttest.Dataset, dry bool) ImportRun {
	t.Helper()
	artifact, err := ingest.Acquire(context.Background(), s.dir, d.Source, d.Write(t), false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(context.Background(), r.Hash, d.Source, artifact, dry)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func approveFixture(t testing.TB, s *Store, r *catalog.Registry, d ingesttest.Dataset, run ImportRun) {
	t.Helper()
	if err := s.ApproveImport(context.Background(), run.ID, run.ReportSHA256, "SYNTHETIC TEST REVIEWER", true, true, d.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
}

func TestQuranPublicationSearchAndRevisions(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	ctx := context.Background()
	var firstArabic ImportRun
	var arabic ingesttest.Dataset
	for _, role := range []string{"arabic", "translation", "transliteration"} {
		d := ingesttest.Build(t, role, "1")
		run := stageFixture(t, s, r, d, false)
		if run.State != "awaiting-review" {
			t.Fatal(run.State)
		}
		if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
			t.Fatal("unapproved publication", err)
		}
		if err := s.ApproveImport(ctx, run.ID, strings.Repeat("0", 64), "SYNTHETIC", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
			t.Fatal("wrong report", err)
		}
		if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
			t.Fatal("unnamed reviewer", err)
		}
		approveFixture(t, s, r, d, run)
		if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
			t.Fatal(err)
		}
		if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
			t.Fatal("idempotent promotion", err)
		}
		again := stageFixture(t, s, r, d, false)
		if again.ID != run.ID || again.State != "published" {
			t.Fatal("not idempotent", again.State)
		}
		if role == "arabic" {
			firstArabic = again
			arabic = d
		}
		texts, err := s.QuranRead(ctx, 2, 1, 3, d.Source.Quran.EditionID, again.ReleaseID)
		if err != nil {
			t.Fatal(err)
		}
		if len(texts) != 3 || texts[1].Header != "" {
			t.Fatal("heading appeared on numbered verse")
		}
		for _, v := range texts {
			var original string
			for _, p := range v.Passages {
				if p.Role == "verse" {
					original = p.Original
				}
			}
			expected := d.Records[7+v.Ayah-1].Text
			if original != expected {
				t.Fatalf("original changed %s", original)
			}
		}
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal("published integrity", err)
	}
	for _, tc := range []struct{ input, mode, edition, match string }{
		{"نص تجريبي", "normalized", "synthetic-quran-arabic", "Verse/text"},
		{"SYNTHETIC library index", "exact", "synthetic-quran-translation", "Verse/text"},
		{"archivenote", "normalized", "synthetic-quran-translation", "Explanatory note"},
		{"tawhid", "normalized", "synthetic-quran-transliteration", "Verse/text"},
	} {
		q, err := search.Compile(tc.input, tc.mode)
		if err != nil {
			t.Fatal(err)
		}
		q.Edition, q.Corpus = tc.edition, "quran"
		page, err := s.Search(ctx, q, "")
		if err != nil || len(page.Documents) == 0 || page.Documents[0].MatchType != tc.match {
			t.Fatalf("search %s: %+v %v", tc.input, page, err)
		}
	}
	// A failed activation/index rebuild leaves the previously published release intact.
	updated := ingesttest.Build(t, "arabic", "2")
	updated.Source.Translators = []string{"SYNTHETIC metadata contributor"}
	run := stageFixture(t, s, r, updated, false)
	var report ingest.Report
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		t.Fatal(err)
	}
	if report.Diff.ChangedText != 1 || report.Diff.Added != 0 || report.Diff.Removed != 0 || report.Diff.ChangedHeaders != 0 {
		t.Fatalf("bad keyed diff: %+v", report.Diff)
	}
	approveFixture(t, s, r, updated, run)
	if _, err := s.db.Exec(`CREATE TRIGGER fail_publication BEFORE INSERT ON search_projections BEGIN SELECT RAISE(ABORT,'injected publication failure'); END;`); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, updated.Source, r.Hash); err == nil {
		t.Fatal("injected failure not detected")
	}
	if _, err := s.db.Exec("DROP TRIGGER fail_publication"); err != nil {
		t.Fatal(err)
	}
	selected, err := s.QuranEditionSelection(ctx, arabic.Source.Quran.EditionID, "")
	if err != nil || selected.ReleaseID != firstArabic.ReleaseID {
		t.Fatal("active release changed on rollback", err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal("FTS after rollback", err)
	}
	if err := s.PromoteImport(ctx, run.ID, updated.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
	old, err := s.QuranRead(ctx, 2, 3, 3, arabic.Source.Quran.EditionID, firstArabic.ReleaseID)
	if err != nil || strings.Contains(old[0].Passages[0].Original, "UPDATE") {
		t.Fatal("historical revision changed", err)
	}
	current, err := s.ImportRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	newText, err := s.QuranRead(ctx, 2, 3, 3, updated.Source.Quran.EditionID, current.ReleaseID)
	if err != nil || !strings.Contains(newText[0].Passages[0].Original, "UPDATE") {
		t.Fatal("update unavailable", err)
	}
	if old[0].Translators != "" || newText[0].Translators != "SYNTHETIC metadata contributor" {
		t.Fatal("historical attribution silently changed")
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	// Every entry point applies current source/edition grants, including notes.
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='unknown' WHERE source_id='synthetic-quran-translation'`); err != nil {
		t.Fatal(err)
	}
	editions, err := s.QuranEditions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range editions {
		if e.Role == "translation" {
			t.Fatal("restricted edition listed")
		}
	}
	q, _ := search.Compile("archivenote", "normalized")
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) != 0 {
		t.Fatal("restricted note searchable", err)
	}
	document := "quran-synthetic-quran-translation-001-001"
	if _, err := s.Document(ctx, document, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("restricted document", err)
	}
	if err := s.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	// All network-independent readers work concurrently after a reopen.
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(ctx, s.dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			_, err := reader.QuranRead(ctx, 112, 1, 4, arabic.Source.Quran.EditionID, firstArabic.ReleaseID)
			if err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
}

func TestImportTamperingAndIsolation(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	ctx := context.Background()
	d := ingesttest.Build(t, "translation", "1")
	run := stageFixture(t, s, r, d, false)
	if _, err := s.db.Exec("UPDATE import_runs SET report=report||' ' WHERE id=?", run.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("modified report", err)
	}
	if _, err := s.db.Exec("UPDATE import_runs SET report=? WHERE id=?", run.Report, run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE staged_quran SET original='changed' WHERE run_id=? AND surah=1 AND ayah=1", run.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("modified staged text", err)
	}
	// Even a locally recomputed record hash cannot evade the dataset digest.
	v := d.Records[0]
	v.Text = "changed"
	if _, err := s.db.Exec("UPDATE staged_quran SET record_hash=? WHERE run_id=? AND surah=1 AND ayah=1", ingest.RecordHash(v), run.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("rehashed staged tamper", err)
	}
	if _, err := s.db.Exec("UPDATE staged_quran SET original=?,record_hash=? WHERE run_id=? AND surah=1 AND ayah=1", d.Records[0].Text, ingest.RecordHash(d.Records[0]), run.ID); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(s.dir, "artifacts", "sha256", d.Source.Quran.SHA256)
	if err := os.WriteFile(artifact, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC", true, true, d.Source, r.Hash); err == nil {
		t.Fatal("modified artifact")
	}
	if err := os.WriteFile(artifact, d.Body, 0600); err != nil {
		t.Fatal(err)
	}
	dry := stageFixture(t, s, r, d, true)
	if err := s.ApproveImport(ctx, dry.ID, dry.ReportSHA256, "SYNTHETIC", true, true, d.Source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("dry run approved", err)
	}
	if err := s.PromoteImport(ctx, dry.ID, d.Source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("dry run published", err)
	}
	approveFixture(t, s, r, d, run)
	restricted := d.Source
	restricted.Rights.Permissions = map[string]string{"fetch": "allow", "store": "allow", "index": "unknown", "display": "allow"}
	if err := s.PromoteImport(ctx, run.ID, restricted, r.Hash); err == nil {
		t.Fatal("unknown index grant allowed")
	}
	if _, err := s.StageImport(ctx, r.Hash, r.Sources[0], ingest.Artifact{}, false); err == nil {
		t.Fatal("real source in development database")
	}
	production, pr, _ := newLibrary(t, false)
	a, err := ingest.Acquire(ctx, production.dir, d.Source, d.Write(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := production.StageImport(ctx, pr.Hash, d.Source, a, false); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("synthetic approval in production", err)
	}
}

func TestQuranFreshnessAndArtifactBackup(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := context.Background()
	d := ingesttest.Build(t, "translation", "1")
	d.Source.Quran.RequiresCurrent = true
	run := stageFixture(t, s, r, d, false)
	approveFixture(t, s, r, d, run)
	if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("missing provider check", err)
	}
	if err := s.RecordSourceCheck(ctx, d.Source.ID, "1"); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, d.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordSourceCheck(ctx, d.Source.ID, "2"); err != nil {
		t.Fatal(err)
	}
	editions, err := s.QuranEditions(ctx)
	if err != nil || len(editions) != 0 {
		t.Fatal("outdated version visible", editions, err)
	}
	if err := s.RecordSourceCheck(ctx, d.Source.ID, "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE source_checks SET valid_until='2000-01-01T00:00:00Z' WHERE source_id=?", d.Source.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Document(ctx, "quran-synthetic-quran-translation-001-001", ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("expired direct document", err)
	}
	q, _ := search.Compile("archivenote", "normalized")
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) > 0 {
		t.Fatal("expired note search", err)
	}
	if err := s.RecordSourceCheck(ctx, d.Source.ID, "1"); err != nil {
		t.Fatal(err)
	}
	// Registry maintenance backs up the pre-change database plus its source artifacts.
	revised := *r
	revised.Scope += "; SYNTHETIC backup test"
	b, err := json.Marshal(revised)
	if err != nil {
		t.Fatal(err)
	}
	next, err := catalog.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, next, "test"); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "backups", "*.sqlite"))
	if err != nil || len(files) != 1 {
		t.Fatal("backup", files, err)
	}
	restore := filepath.Join(t.TempDir(), "restored")
	if err := os.MkdirAll(filepath.Join(restore, "artifacts", "sha256"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{files[0], filepath.Join(restore, "library.sqlite")}, {files[0] + ".artifacts/" + d.Source.Quran.SHA256, filepath.Join(restore, "artifacts", "sha256", d.Source.Quran.SHA256)}} {
		b, err := os.ReadFile(pair[0])
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pair[1], b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := Open(ctx, restore, true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.Verify(ctx); err != nil {
		t.Fatal("restored Quran integrity", err)
	}
}

func TestUpgradeFromM1b(t *testing.T) {
	for _, seed := range []bool{false, true} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			ctx := context.Background()
			dir := filepath.Join(t.TempDir(), "library")
			r, err := catalog.Load("")
			if err != nil {
				t.Fatal(err)
			}
			s, err := Open(ctx, dir, true, true)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err := s.db.Exec(query("history-create") + migration); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(query("history-insert"), 1, fmt.Sprintf("%x", sha256.Sum256([]byte(migration))), "2026-01-01T00:00:00Z", "M1b-test"); err != nil {
				t.Fatal(err)
			}
			if seed {
				if err := s.SeedDevelopment(ctx); err == nil {
					t.Fatal("old schema should require migrate")
				}
				if _, err := s.db.Exec("UPDATE library_state SET development=1 WHERE id=1"); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.CheckSchema(ctx); !errors.Is(err, ErrIntegrity) {
				t.Fatal("pending schema accepted", err)
			}
			if err := s.Migrate(ctx, r, "M2-test"); err != nil {
				t.Fatal(err)
			}
			if err := s.Verify(ctx); err != nil {
				t.Fatal(err)
			}
			files, err := filepath.Glob(filepath.Join(dir, "backups", "*.sqlite"))
			if err != nil || len(files) != 1 {
				t.Fatal("missing stopped backup", files, err)
			}
			if seed {
				dev, _, _, err := s.State(ctx)
				if err != nil || !dev {
					t.Fatal("development marker lost", err)
				}
				if err := s.SeedDevelopment(ctx); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
