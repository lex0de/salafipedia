// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/fixture.go

package books

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	model "github.com/lex0de/salafipedia/internal/books"
	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/rights"
)

// Development produces invented reading units and annotations in the JSONL format.
func Development(language, target string, count int) (catalog.Source, []byte) {
	id := "synthetic-book-" + language
	grant := rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "deny"}
	s := catalog.Source{ID: id, Title: "SYNTHETIC catalogue workbook", Kind: "book", Provider: "SYNTHETIC fixtures", Authors: []string{"SYNTHETIC editor"}, Languages: []string{language}, Status: "conditional"}
	if language == "en" {
		s.Translators = []string{"SYNTHETIC translator"}
	}
	s.Rights.Permissions = grant
	s.Book = &catalog.LocalSource{CollectionID: "synthetic-workbook", EditionID: id, Language: language, Version: "1", Format: "salafipedia-book-jsonl-v1", MaxBytes: 32 << 20, ExpectedRecords: count, Volumes: 2, ExpectedChapters: 2, ChapterInventory: fmt.Sprintf("%x", sha256.Sum256([]byte("cards\nblue\n"))), InventoryEvidence: "SYNTHETIC generated card inventory", Conventions: "SYNTHETIC page labels", Notice: "SYNTHETIC non-religious engineering example", Qualified: true, Synthetic: true, Coverage: "complete"}
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	header := hadith.Header{Format: s.Book.Format, CollectionID: s.Book.CollectionID, EditionID: id, Language: language, Version: "1", Book: &model.Header{Volumes: []string{"1", "2"}}, Sections: []hadith.Section{{
		ID: "cards", Kind: "section", Position: 1, Arabic: "بطاقات تجريبية", English: "SYNTHETIC cards",
	}, {ID: "blue", Parent: "cards", Kind: "section", Position: 2, Arabic: "البطاقة الزرقاء", English: "SYNTHETIC blue cards"}}}
	_ = encoder.Encode(header)
	inventory := sha256.New()
	for i := 1; i <= count; i++ {
		loc := &model.Location{Volume: "1", Page: fmt.Sprint((i-1)/3 + 25), Basis: "print"}
		text := "SYNTHETIC blue catalogue card."
		if language == "ar" {
			text = "بِطَاقَةٌ تَجْرِيبِيَّةٌ زَرْقَاء"
		}
		rec := hadith.Record{ID: fmt.Sprintf("card-%d", i), Position: i, Chapter: "cards", Location: loc, Passages: []hadith.Component{{Role: "body", Language: language, Text: text, SourceID: id, Permissions: grant}}}
		if i%2 == 0 {
			rec.Chapter = "blue"
			loc.Volume = "2"
		}
		if i == 1 {
			note := hadith.Component{Role: "note", Language: language, Text: "SYNTHETIC [original footnote] <em>preserve literally</em>.", SourceID: id, Permissions: grant}
			rec.Passages = append(rec.Passages, note)
			hidden := note
			hidden.Permissions = copiedPermissions(grant)
			hidden.Text = "SYNTHETIC bookprivatecanary"
			hidden.Permissions["display"] = "deny"
			rec.Passages = append(rec.Passages, hidden)
			ref := note
			ref.Role = "reference"
			ref.Text = "SYNTHETIC bibliography line"
			rec.Passages = append(rec.Passages, ref)
			loc.References = []model.Reference{{Ordinal: 3, Kind: "source", State: "verified-external", Target: "https://example.org/fixture", Evidence: "SYNTHETIC reference ledger"}}
			if target != "" {
				rec.Relations = []hadith.Relation{{Kind: "translation", TargetVersion: target, Verified: true, Evidence: "SYNTHETIC card correspondence"}}
			}
		}
		fmt.Fprintln(inventory, rec.ID)
		_ = encoder.Encode(rec)
	}
	s.Book.SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw.Bytes()))
	s.Book.Bytes = int64(raw.Len())
	s.Book.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	return s, raw.Bytes()
}
