// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/writing_fixture.go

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
	"github.com/lex0de/salafipedia/internal/writing"
)

// WritingDevelopment produces invented catalogue maintenance records for testing.
func WritingDevelopment(kind, lang, target string, count int) (catalog.Source, []byte) {
	id := "synthetic-writing-" + kind + "-" + lang
	grant := rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "deny"}
	edition := "SYNTHETIC catalogue maintenance " + kind + " (" + lang + ")"
	s := catalog.Source{ID: id, Title: edition, Kind: kind, Provider: "SYNTHETIC fixtures", Authors: []string{"SYNTHETIC catalogue team"}, Languages: []string{lang}, Status: "conditional"}
	s.Rights.Permissions = grant
	s.Editions = []catalog.Edition{{ID: id, Title: edition, Language: lang}}
	s.Writing = &catalog.LocalSource{
		CollectionID: "synthetic-maintenance-" + kind, EditionID: id, Language: lang, Version: "1",
		Format: "salafipedia-writing-jsonl-v1", MaxBytes: 32 << 20, ExpectedRecords: count, Volumes: 1, ExpectedChapters: 1,
		ChapterInventory: fmt.Sprintf("%x", sha256.Sum256([]byte("cards\n"))), InventoryEvidence: "SYNTHETIC inventory",
		Conventions: "SYNTHETIC document locators", Notice: "SYNTHETIC catalogue maintenance. No religious content.", Qualified: true, Synthetic: true, Coverage: "complete",
	}
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	_ = encoder.Encode(hadith.Header{Format: s.Writing.Format, CollectionID: s.Writing.CollectionID, EditionID: id, Language: lang, Version: "1",
		Book:     &model.Header{Volumes: []string{"unlabelled"}},
		Sections: []hadith.Section{{ID: "cards", Kind: "section", Position: 1, Arabic: "بطاقات تجريبية", English: "SYNTHETIC cards"}}})
	inventory := sha256.New()
	for i := 1; i <= count; i++ {
		recordID := fmt.Sprintf("card-%d", i)
		metadata := writing.Metadata{Type: kind, Gregorian: "2001-01-02",
			Credits: []writing.Credit{{Agent: "synthetic-editor-a", Role: "author"}}}
		role, text := "body", "SYNTHETIC blue catalogue tray.\nPlease return each record card."
		if kind == "fatwa" {
			role = "answer"
			metadata.Number = fmt.Sprintf("C-%d", i)
			metadata.Credits = []writing.Credit{{Agent: "synthetic-review-board", Role: "institution"}, {Agent: "synthetic-editor-a", Role: "signatory"}, {Agent: "synthetic-editor-b", Role: "signatory"}}
		} else if i%2 == 0 {
			metadata.Type = "transcript"
			metadata.Credits[0].Role = "speaker"
			metadata.Transcript = &writing.Transcript{Series: "SYNTHETIC catalogue workshop", Session: "2", Revision: "fixture-v1", Status: "edited"}
		}
		if lang == "ar" {
			text = "بِطَاقَةٌ تَجْرِيبِيَّةٌ زَرْقَاء.\nأعِد البطاقة إلى الدرج."
		} else if target != "" {
			metadata.Credits = append(metadata.Credits, writing.Credit{Agent: "synthetic-translator", Role: "translator"})
		}
		copyable := copiedPermissions(grant)
		if i%3 == 0 {
			copyable["export"] = "deny"
		}
		passage := func(role, body string, p rights.Permissions) hadith.Component {
			return hadith.Component{Role: role, Language: lang, Text: body, SourceID: id, Permissions: p}
		}
		rec := hadith.Record{Writing: &metadata, ID: recordID, Position: i, Chapter: "cards",
			Location: &model.Location{Volume: "unlabelled", Basis: "section"},
			Passages: []hadith.Component{passage(role, text, copyable)}}
		if i == 1 {
			rec.Passages = append(rec.Passages, passage("title", "SYNTHETIC catalogue tray", grant),
				passage("note", "SYNTHETIC original note <script>alert(1)</script>", grant),
				passage("reference", "SYNTHETIC registry index, card A", grant))
			rec.Location.References = []model.Reference{{Ordinal: 3, Kind: "source", State: "unresolved"}}
			if kind == "fatwa" {
				rec.Passages = append(rec.Passages, passage("question", "SYNTHETIC Where is the sorting drawer?", grant))
			}
			hidden := copiedPermissions(grant)
			hidden["display"] = "deny"
			rec.Passages = append(rec.Passages, passage("note", "SYNTHETIC writingprivatecanary", hidden))
			if target != "" {
				rec.Relations = []hadith.Relation{{Kind: "translation", TargetVersion: target, Verified: true, Evidence: "SYNTHETIC correspondence ledger"}}
			}
		}
		fmt.Fprintln(inventory, recordID)
		_ = encoder.Encode(rec)
	}
	s.Writing.SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw.Bytes()))
	s.Writing.Bytes = int64(raw.Len())
	s.Writing.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	return s, raw.Bytes()
}
