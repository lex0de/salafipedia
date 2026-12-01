// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/hadith/fixture.go

package hadith

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/lex0de/salafipedia/internal/catalog"
	model "github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/rights"
)

// Development constructs invented catalogue prose, never religious quotations.
// Its synthetic grants cannot authorize any external edition.
func Development(language, revision, targetVersion string) (catalog.Source, []byte) {
	id := "synthetic-hadith-" + language
	allow := func() rights.Permissions {
		return rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "deny"}
	}
	header := model.Header{Format: "salafipedia-hadith-jsonl-v1", CollectionID: "bukhari", EditionID: id, Language: language, Version: revision, Sections: []model.Section{
		{ID: "book-a", Kind: "book", Number: "1", Arabic: "كتاب تجريبي", English: "SYNTHETIC catalogue book A", Position: 1},
		{ID: "chapter-a", Parent: "book-a", Kind: "chapter", Number: "1", Arabic: "فصل تجريبي", English: "SYNTHETIC catalogue chapter A", Position: 2},
		{ID: "book-b", Kind: "book", Number: "2", English: "SYNTHETIC catalogue book B", Position: 3},
		{ID: "chapter-b", Parent: "book-b", Kind: "chapter", Number: "1", English: "SYNTHETIC catalogue chapter B", Position: 4},
	}}
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(header)
	inventory := sha256.New()
	for i, n := range []string{"1", "1a", "1b", "1234a", "12/45", "9007199254740993"} {
		key := fmt.Sprintf("sample-%d", i+1)
		fmt.Fprintln(inventory, key)
		text := fmt.Sprintf("SYNTHETIC catalogue index record %s. Invented library description, not a hadith. Revision %s.", n, revision)
		if language == "ar" {
			text = "نَصٌّ تَجْرِيبِيٌّ لِلْفَهْرَسِ SYNTHETIC " + n + " revision " + revision
		}
		v := model.Record{ID: key, Position: i + 1, Book: "book-a", Chapter: "chapter-a", Numbers: []model.Number{{Scheme: "provider", Value: n}, {Scheme: "in-book-1", Value: n}}, Passages: []model.Component{{Role: "continuous", Text: text, Language: language, SourceID: id, Permissions: allow()}}}
		if i > 2 {
			v.Book = "book-b"
			v.Chapter = "chapter-b"
			v.Numbers[1].Scheme = "in-book-2"
		}
		if i == 0 {
			v.Passages = append(v.Passages, model.Component{Role: "narrator", Text: "SYNTHETIC catalogue narrator", Language: language, SourceID: id, Permissions: allow()})
			for _, label := range []string{"A", "B"} {
				v.Passages = append(v.Passages, model.Component{Role: "grade", Text: "SYNTHETIC assessment " + label + "; not a religious grading", Language: language, SourceID: id, Permissions: allow(), Scholar: "SYNTHETIC reviewer " + label, Work: "SYNTHETIC test register", Reference: "synthetic-entry-1", Revision: revision, Qualification: "Invented engineering example", Verification: "verified"})
			}
			denied := allow()
			denied["display"] = "deny"
			denied["index"] = "deny"
			denied["export"] = "deny"
			v.Passages = append(v.Passages, model.Component{Role: "note", Text: "SYNTHETIC PRIVATE forbiddencanary", Language: language, SourceID: id, Permissions: denied})
			if targetVersion != "" {
				v.Relations = []model.Relation{{TargetVersion: targetVersion, Kind: "translation", Evidence: "SYNTHETIC explicit correspondence for these two invented records only", Verified: true}}
			}
		}
		if i == 1 {
			v.Passages = append(v.Passages, model.Component{Role: "note", Text: "SYNTHETIC <script>alert('x')</script> [original punctuation].", Language: language, SourceID: id, Permissions: allow()})
		}
		_ = enc.Encode(v)
	}
	source := catalog.Source{ID: id, Title: "SYNTHETIC hadith-shaped " + language + " engineering edition", Kind: "hadith", Provider: "SYNTHETIC local fixture", Status: "conditional", Authors: []string{"SYNTHETIC catalogue compiler"}, Languages: []string{language}}
	if language == "en" {
		source.Translators = []string{"SYNTHETIC test translator"}
	}
	source.Rights.Permissions = allow()
	source.Hadith = &catalog.HadithSource{CollectionID: "bukhari", EditionID: id, Language: language, Version: revision, Format: header.Format, SHA256: fmt.Sprintf("%x", sha256.Sum256(body.Bytes())), Bytes: int64(body.Len()), MaxBytes: 1 << 20, ExpectedRecords: 6, InventorySHA256: fmt.Sprintf("%x", inventory.Sum(nil)), InventoryEvidence: "SYNTHETIC six explicitly enumerated catalogue record identifiers", Conventions: "SYNTHETIC textual numbering, source order, independent language editions", Notice: "SYNTHETIC engineering content. No religious quotations, narrators or gradings are asserted.", Qualified: true, Synthetic: true, Coverage: "partial"}
	return source, body.Bytes()
}
