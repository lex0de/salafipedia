// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dua_test.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/ingest"
	dua "github.com/lex0de/salafipedia/internal/ingest/dua"
	"github.com/lex0de/salafipedia/internal/ingest/ingesttest"
	"github.com/lex0de/salafipedia/internal/search"
)

func TestDuaPublicationAndPermissions(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	if err := s.SeedDuaDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDuaDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	ed, err := s.DuaEditions(ctx)
	if err != nil || len(ed) != 3 {
		t.Fatal(ed, err)
	}
	for _, e := range ed {
		if e.Count != 5 {
			t.Fatal(e)
		}
	}
	root := duaDocument("synthetic-dua-ar", "card-morning")
	q := DuaSelection{Document: root, Edition: "synthetic-dua-ar", Mode: "combined"}
	cards, err := s.DuaRead(ctx, q)
	if err != nil || len(cards) != 3 {
		t.Fatal(len(cards), err)
	}
	q.Version = cards[0].Version
	if cards[0].Texts[0].Text != "SYNTHETIC بِطَاقَةٌ تَجْرِيبِيَّةٌ" {
		t.Fatal("original bytes changed")
	}
	for _, c := range cards {
		if strings.Contains(mustJSON(c), "duaprivatecanary") {
			t.Fatal("restricted note")
		}
	}
	for _, tc := range []struct {
		term, lang string
		n          int
	}{{"بطاقة", "ar", 1}, {"reading", "en", 1}, {"bitaqah", "ar-Latn", 1}, {"duaprivatecanary", "en", 0}, {"catalogue cards", "en", 1}} {
		query, err := search.Compile(tc.term, "normalized")
		if err != nil {
			t.Fatal(err)
		}
		query.Corpus = "dua"
		query.Filters = search.Filters{Collection: "hisn-al-muslim", Chapter: "cards", Language: tc.lang, Context: "morning"}
		page, err := s.Search(ctx, query, "")
		if err != nil || len(page.Documents) != tc.n {
			t.Fatalf("%s matches %d: %v", tc.term, len(page.Documents), err)
		}
	}
	daily, err := s.DuaRead(ctx, DuaSelection{Topic: "morning", Daily: true, Mode: "combined"})
	if err != nil || len(daily) != 3 {
		t.Fatal("daily", len(daily), err)
	}
	if _, err := s.db.Exec(`UPDATE dua_components SET display='deny' WHERE role='context' AND topic='morning'
		AND passage_id IN(SELECT p.id FROM passages p JOIN dua_entries e ON e.version_id=p.version_id WHERE e.edition_id!='synthetic-dua-ar')`); err != nil {
		t.Fatal(err)
	}
	daily, err = s.DuaRead(ctx, DuaSelection{Topic: "morning", Daily: true, Mode: "english", Print: true})
	if err != nil || len(daily) != 1 || daily[0].Language != "en" {
		t.Fatal("daily translation must follow the reviewed Arabic correspondence", daily, err)
	}
	for _, passage := range daily[0].Texts {
		if passage.Role == "context" {
			t.Fatal("restricted classification appeared through a mapping")
		}
	}
	if _, err := s.db.Exec(`UPDATE dua_components SET export='deny' WHERE role='repetition'`); err != nil {
		t.Fatal(err)
	}
	cards, err = s.DuaRead(ctx, q)
	if err != nil || !errors.Is(CheckDuaPrint(cards), ingest.ErrPermission) {
		t.Fatal("revoked export", err)
	}
	if err := s.SeedHadithDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	h, err := s.Hadith(ctx, hadithDocument("synthetic-hadith-ar", "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReviewDuaReference(ctx, q.Version, 2, "Muslim 2", h.Document.Version, "Synthetic correspondence exercise", "Synthetic tester"); err == nil {
		t.Fatal("accepted wrong target")
	}
	if err := s.ReviewDuaReference(ctx, q.Version, 2, "Bukhari [synthetic-hadith-ar;provider] 1", h.Document.Version, "Synthetic correspondence exercise", "Synthetic tester"); err != nil {
		t.Fatal(err)
	}
	cards, err = s.DuaRead(ctx, q)
	if err != nil || cards[0].Texts[2].Link == "" || cards[0].Texts[2].Detail.State != "verified-local" {
		t.Fatal("reference missing", err)
	}
	if _, err := s.db.Exec(`UPDATE sources SET enabled=0 WHERE id='synthetic-hadith-ar'`); err != nil {
		t.Fatal(err)
	}
	cards, err = s.DuaRead(ctx, q)
	if err != nil || cards[0].Texts[2].Link != "" || cards[0].Texts[2].Detail.State != "not-admitted" {
		t.Fatal("revoked reference leaked", err)
	}
	if _, err := s.db.Exec(`UPDATE dua_components SET display='deny' WHERE role='arabic'`); err != nil {
		t.Fatal(err)
	}
	cards, err = s.DuaRead(ctx, q)
	if err != nil || len(cards) != 0 {
		t.Fatal("restricted historical version or related content leaked", err)
	}
	if _, err := s.Document(ctx, root, q.Version); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("generic access leak", err)
	}
	data := ingesttest.Build(t, "arabic", "1")
	run := stageFixture(t, s, r, data, false)
	approveFixture(t, s, r, data, run)
	if err := s.PromoteImport(ctx, run.ID, data.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
	var target string
	if err := s.db.QueryRow(`SELECT version_id FROM quran_verses WHERE surah=2 AND ayah=255`).Scan(&target); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := checkDuaTarget(ctx, tx, "٢:٢٥٥", target); err != nil {
		t.Fatal(err)
	}
	if err := checkDuaTarget(ctx, tx, "2:256", target); err == nil {
		t.Fatal("incorrect Quran cross-reference")
	}
}

func TestDuaRollback(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, body := dua.Development("en", map[string]string{"card-morning": "unknown-version"})
	path := filepath.Join(t.TempDir(), "cards.jsonl")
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
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic tester", true, true, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("wrong mapping target accepted", err)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM dua_entries").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestDuaUpdateKeepsCitedVersion(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	if err := s.SeedDuaDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	root := duaDocument("synthetic-dua-ar", "card-morning")
	original, err := s.Document(ctx, root, "")
	if err != nil {
		t.Fatal(err)
	}
	source, body := dua.Development("ar", nil)
	body = []byte(strings.ReplaceAll(string(body), `"version":"1"`, `"version":"2"`))
	body = []byte(strings.Replace(string(body), "SYNTHETIC بِطَاقَةٌ", "SYNTHETIC updated بِطَاقَةٌ", 1))
	source.Dua.Version = "2"
	source.Dua.Bytes = int64(len(body))
	source.Dua.SHA256 = ingest.Hash(body)
	path := filepath.Join(t.TempDir(), "revision.jsonl")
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
	var report HadithReport
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil || report.Diff.ChangedText != 1 || report.Diff.Added != 0 {
		t.Fatal(report.Diff, err)
	}
	publishHadithTest(t, s, r, source, run)
	current, err := s.Document(ctx, root, "")
	if err != nil || current.Version == original.Version || !strings.Contains(current.Original, "updated") {
		t.Fatal("revision not active", err)
	}
	old, err := s.Document(ctx, root, original.Version)
	if err != nil || old.Original != original.Original {
		t.Fatal("old citation changed", err)
	}
	related, err := s.DuaRead(ctx, DuaSelection{Document: root, Edition: "synthetic-dua-ar", Mode: "combined"})
	if err != nil || len(related) != 1 {
		t.Fatal("reused unreviewed old crosswalk", err, len(related))
	}
}
