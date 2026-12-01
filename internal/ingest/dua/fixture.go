// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/dua/fixture.go

package dua

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/dua"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/rights"
)

// Development produces invented catalogue cards with no religious instructions.
func Development(language string, targets map[string]string) (catalog.Source, []byte) {
	id := "synthetic-dua-" + map[string]string{"ar": "ar", "en": "en", "ar-Latn": "latin"}[language]
	grant := rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "deny"}
	h := hadith.Header{Format: "salafipedia-dua-jsonl-v1", CollectionID: "hisn-al-muslim", EditionID: id, Language: language, Version: "1", Sections: []hadith.Section{{ID: "cards", Kind: "chapter", Number: "1", English: "SYNTHETIC catalogue cards", Position: 1}, {ID: "labels", Kind: "chapter", Number: "2", English: "SYNTHETIC reading labels", Position: 2}}}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	_ = enc.Encode(h)
	inventory := sha256.New()
	for i, topic := range []string{"morning", "evening", "waking", "sleeping", "after-salah"} {
		key := "card-" + topic
		fmt.Fprintln(inventory, key)
		role := map[string]string{"ar": "arabic", "en": "translation", "ar-Latn": "transliteration"}[language]
		component := func(role, text string) hadith.Component {
			return hadith.Component{Role: role, Text: text, Language: language, SourceID: id, Permissions: grant}
		}
		body := map[string]string{"ar": "بِطَاقَةٌ تَجْرِيبِيَّةٌ", "en": "An invented reading card.", "ar-Latn": "Biṭāqah tajrībiyyah."}[language]
		v := hadith.Record{ID: key, Chapter: "cards", Position: i + 1, Attribution: "editorial", Numbers: []hadith.Number{{Scheme: "card", Value: fmt.Sprint(i + 1)}}, Passages: []hadith.Component{component(role, "SYNTHETIC "+body)}}
		if i >= 2 {
			v.Chapter = "labels"
		}
		c := component("context", "SYNTHETIC "+topic+" filing label")
		c.Detail = &dua.Detail{Topic: topic, Origin: "source", Reference: key}
		v.Passages = append(v.Passages, c)
		ref := component("reference", "SYNTHETIC catalogue reference "+key)
		ref.Detail = &dua.Detail{State: "unresolved"}
		v.Passages = append(v.Passages, ref)
		if i < 3 {
			n, m := 2, 4
			p := component("repetition", "SYNTHETIC card exercise: turn the card twice.")
			p.Detail = &dua.Detail{Topic: topic, Context: "SYNTHETIC " + topic + " exercise", Reference: key, CountKind: "exact", Minimum: &n}
			if i == 1 {
				p.Text = "SYNTHETIC exercise: turn two to four cards."
				p.Detail.CountKind = "range"
				p.Detail.Maximum = &m
			}
			if i == 2 {
				p.Text = "SYNTHETIC exercise: turn a card only if the label is visible."
				p.Detail.CountKind = "conditional"
				p.Detail.Minimum = nil
			}
			v.Passages = append(v.Passages, p)
		}
		title := h.Sections[0].English
		if v.Chapter == "labels" {
			title = h.Sections[1].English
		}
		v.Passages = append(v.Passages, component("chapter-title", title))
		if i == 0 {
			p := component("note", "SYNTHETIC private duaprivatecanary")
			p.Permissions = rights.Permissions{"fetch": "allow", "store": "allow", "index": "deny", "display": "deny", "export": "deny", "redistribute": "deny"}
			v.Passages = append(v.Passages, p)
		}
		if t := targets[key]; t != "" {
			v.Relations = []hadith.Relation{{Kind: role, TargetVersion: t, Verified: true, Evidence: "Explicit SYNTHETIC catalogue card correspondence " + key}}
		}
		_ = enc.Encode(v)
	}
	s := catalog.Source{ID: id, Kind: "dua", Title: "SYNTHETIC reading cards " + language, Authors: []string{"SYNTHETIC card editor"}, Provider: "SYNTHETIC local fixture", Status: "conditional", Languages: []string{language}}
	if language != "ar" {
		s.Translators = []string{"SYNTHETIC " + language + " contributor"}
	}
	s.Rights.Permissions = grant
	s.Dua = &catalog.HadithSource{CollectionID: h.CollectionID, EditionID: id, Version: h.Version, Language: language, Format: h.Format, SHA256: fmt.Sprintf("%x", sha256.Sum256(b.Bytes())), Bytes: int64(b.Len()), MaxBytes: 1 << 20, ExpectedRecords: 5, InventorySHA256: fmt.Sprintf("%x", inventory.Sum(nil)), InventoryEvidence: "Five explicitly named synthetic cards", Conventions: "Card number in source order", Notice: "SYNTHETIC engineering exercise. No religious text or prescription.", Qualified: true, Synthetic: true, Coverage: "partial"}
	return s, b.Bytes()
}
