// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/book_test.go

package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/books"
	"github.com/lex0de/salafipedia/internal/search"
)

func TestBookPublication(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, raw := parser.Development("ar", "", 48)
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("unapproved edition", err)
	}
	if err := s.ApproveImport(ctx, run.ID, strings.Repeat("0", 64), "Synthetic test", true, true, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("wrong report hash", err)
	}
	publishHadithTest(t, s, r, source, run)
	again, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil || again.ID != run.ID || again.State != "published" {
		t.Fatal("idempotency", again.ID, err)
	}
	for _, tc := range []struct {
		term, mode string
		count      int
	}{
		{"بطاقة", "normalized", 20}, {"بِطَاقَةٌ", "exact", 20}, {"bookprivatecanary", "normalized", 0},
	} {
		q, err := search.Compile(tc.term, tc.mode)
		if err != nil {
			t.Fatal(err)
		}
		q.Corpus = "book"
		q.Work = source.Book.CollectionID
		q.Volume = "1"
		q.Section = "cards"
		page, err := s.Search(ctx, q, "")
		if err != nil || len(page.Documents) != tc.count {
			t.Fatal(tc, page, err)
		}
	}
	chapters, volumes, err := s.BookContents(ctx, source.Book.CollectionID, source.Book.EditionID)
	if err != nil || len(chapters) != 2 || chapters[1].Depth != 1 || len(volumes) != 2 {
		t.Fatal("outline", chapters, volumes, err)
	}
	q := BookQuery{Work: source.Book.CollectionID, Edition: source.Book.EditionID}
	page, next, err := s.ReadBook(ctx, q)
	if err != nil || len(page) != 20 || next != 20 {
		t.Fatal("bounded reader", len(page), next, err)
	}
	cards := page
	q.After = next
	page, next, err = s.ReadBook(ctx, q)
	if err != nil || len(page) != 20 || next != 40 {
		t.Fatal("second page", len(page), next, err)
	}
	card := cards[0]
	if card.Parts[0].Original != "بِطَاقَةٌ تَجْرِيبِيَّةٌ زَرْقَاء" || len(card.Parts) != 3 || card.Parts[2].Link != "https://example.org/fixture" {
		t.Fatal("original or independent permission changed", card.Parts)
	}
	editions, err := s.LocateBook(ctx, q.Work, "", "1", "25", "")
	if err != nil || len(editions) != 1 {
		t.Fatal("verified printed page", editions, err)
	}
	english, data := parser.Development("en", card.Version, 48)
	translated, err := s.localBookFixture(ctx, english, data, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, english, translated)
	editions, err = s.LocateBook(ctx, q.Work, "", "1", "25", "")
	if err != nil || len(editions) != 2 {
		t.Fatal("edition ambiguity", editions, err)
	}
	q = BookQuery{Work: q.Work, Edition: q.Edition, Document: card.ID, Version: card.Version, Parallel: true}
	page, _, err = s.ReadBook(ctx, q)
	if err != nil || len(page) != 2 || page[0].Version != card.Version || page[1].Language != "en" {
		t.Fatal("parallel edition", page, err)
	}
	if _, err := s.db.Exec(`UPDATE book_components SET display='deny' WHERE role='body' AND passage_id IN (SELECT id FROM passages WHERE version_id=?)`, card.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Document(ctx, card.ID, card.Version); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("revoked historical record leaked", err)
	}
	if page, _, err := s.ReadBook(ctx, q); err != nil || len(page) != 0 {
		t.Fatal("parallel relationship leaked a revoked source", err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestBookAssociationRollback(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, raw := parser.Development("en", "missing-version", 2)
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic test", true, true, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal(err)
	}
	if editions, err := s.BookEditions(ctx, source.Book.CollectionID); err != nil || len(editions) != 0 {
		t.Fatal("partial promotion", editions, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestScholarApprovalIsIndependent(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newLibrary(t, false)
	profiles, err := s.Scholars(ctx)
	if err != nil || len(profiles) != 44 {
		t.Fatal(len(profiles), err)
	}
	found := 0
	for _, p := range profiles {
		if MatchScholar(p, "Ibn Taymiyah", true) {
			found++
		}
	}
	if found != 1 {
		t.Fatal("alias not found", found)
	}
	if err := s.ApproveScholar(ctx, "ibn-taymiyyah", "Synthetic test reviewer"); err != nil {
		t.Fatal(err)
	}
	profiles, err = s.Scholars(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range profiles {
		if p.ID == "ibn-taymiyyah" && (p.Status != "approved" || p.Local) {
			t.Fatal("identity review admitted a work", p)
		}
	}
}

func TestBookCrossCorpusPermission(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	if err := s.SeedHadithDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	target, err := s.Hadith(ctx, hadithDocument("synthetic-hadith-ar", "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	source, raw := parser.Development("en", "", 4)
	lines := bytes.Split(raw, []byte("\n"))
	var passage hadith.Record
	if err := json.Unmarshal(lines[1], &passage); err != nil {
		t.Fatal(err)
	}
	passage.Location.References[0].Kind = "hadith"
	passage.Location.References[0].State = "verified-local"
	passage.Location.References[0].Target = target.Document.Version
	lines[1], err = json.Marshal(passage)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Join(lines, []byte("\n"))
	source.Book.SHA256, source.Book.Bytes = ingest.Hash(raw), int64(len(raw))
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, source, run)
	selection := BookQuery{Work: source.Book.CollectionID, Edition: source.Book.EditionID}
	records, _, err := s.ReadBook(ctx, selection)
	if err != nil || len(records) == 0 {
		t.Fatal(err)
	}
	reference := records[0].Parts[2]
	if !strings.HasSuffix(reference.Link, "/versions/"+target.Document.Version) {
		t.Fatal("exact target absent", reference)
	}
	if _, err := s.db.Exec(`UPDATE sources SET enabled=0 WHERE id=?`, target.Document.SourceID); err != nil {
		t.Fatal(err)
	}
	records, _, err = s.ReadBook(ctx, selection)
	if err != nil || len(records) == 0 {
		t.Fatal(err)
	}
	ref := records[0].Parts[2]
	if ref.Original != reference.Original || ref.Link != "" || ref.State != "target unavailable" {
		t.Fatal("revocation altered a citation or leaked its target", ref)
	}
}
