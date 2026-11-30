// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/ingesttest/fixture.go

// Package ingesttest constructs invented keyed structural fixtures for tests.
// No generated sentence is a Quran verse or translation of a religious text.
package ingesttest

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/quran"
	"github.com/lex0de/salafipedia/internal/rights"
)

// Dataset supplies exact bytes, explicit keyed originals and a test-only source.
type Dataset struct {
	Source  catalog.Source
	Body    []byte
	Records []quran.Verse
}

// Build creates a full-shaped, unmistakably synthetic independent edition.
func Build(t testing.TB, role, revision string) Dataset {
	t.Helper()
	surahs, err := quran.Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	var csvWriter *csv.Writer
	if role == "arabic" {
		body.WriteString("<quran>\n")
	} else if role == "translation" {
		csvWriter = csv.NewWriter(&body)
		if err := csvWriter.Write([]string{"Translation Info: SYNTHETIC publisher; no religious content", "", "", "", ""}); err != nil {
			t.Fatal(err)
		}
		if err := csvWriter.Write([]string{"id", "sura", "aya", "translation", "footnotes"}); err != nil {
			t.Fatal(err)
		}
	}
	opening := "SYNTHETIC OPENING; NOT RELIGIOUS TEXT"
	var records []quran.Verse
	id := 0
	for _, surah := range surahs {
		if role == "arabic" {
			fmt.Fprintf(&body, "<sura index=\"%d\" name=\"SYNTHETIC\">\n", surah.Number)
		}
		for ayah := 1; ayah <= surah.Count; ayah++ {
			id++
			v := quran.Verse{Surah: surah.Number, Ayah: ayah, UpstreamID: fmt.Sprintf("%d:%d", surah.Number, ayah)}
			switch role {
			case "arabic":
				v.Text = fmt.Sprintf("نَصٌّ تَجْرِيبِيٌّ لِلْفَهْرَسِ SYNTHETIC %d:%d", surah.Number, ayah)
				if surah.Number == 1 && ayah == 1 {
					v.Text = opening
				}
				if ayah == 1 && surah.Number != 1 && surah.Number != 9 {
					v.Header = opening
				}
				if surah.Number == 27 && ayah == 30 {
					v.Text += " " + opening
				}
				if surah.Number == 2 && ayah == 3 {
					v.Text += " <script>alert('SYNTHETIC')</script>"
				}
			case "translation":
				v.UpstreamID = fmt.Sprint(id)
				v.Text = fmt.Sprintf("SYNTHETIC library index sample %d:%d [invented explanation].", surah.Number, ayah)
				if ayah == 1 {
					v.Notes = []string{"SYNTHETIC note-only marker archivenote\r\nSecond original line [a] (invented)."}
				}
			case "transliteration":
				v.Text = fmt.Sprintf("SYNTHETIC maktabah tawḥīd ʿaqīdah %d:%d", surah.Number, ayah)
			default:
				t.Fatal("unknown synthetic role")
			}
			if revision == "2" && surah.Number == 2 && ayah == 3 {
				v.Text += " SYNTHETIC UPDATE"
			}
			records = append(records, v)
			if role == "arabic" {
				fmt.Fprintf(&body, "<aya index=\"%d\" text=\"", ayah)
				if err := xml.EscapeText(&body, []byte(v.Text)); err != nil {
					t.Fatal(err)
				}
				body.WriteString("\"")
				if v.Header != "" {
					body.WriteString(" bismillah=\"")
					if err := xml.EscapeText(&body, []byte(v.Header)); err != nil {
						t.Fatal(err)
					}
					body.WriteString("\"")
				}
				body.WriteString("/>\n")
			} else if csvWriter != nil {
				note := ""
				if len(v.Notes) > 0 {
					note = v.Notes[0]
				}
				if err := csvWriter.Write([]string{v.UpstreamID, fmt.Sprint(v.Surah), fmt.Sprint(v.Ayah), v.Text, note}); err != nil {
					t.Fatal(err)
				}
			} else {
				fmt.Fprintf(&body, "%d|%d|%s\n", v.Surah, v.Ayah, v.Text)
			}
		}
		if role == "arabic" {
			body.WriteString("</sura>\n")
		}
	}
	if role == "arabic" {
		body.WriteString("</quran>\n")
	}
	if csvWriter != nil {
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			t.Fatal(err)
		}
	}
	format := map[string]string{"arabic": "tanzil-xml", "translation": "quranenc-csv", "transliteration": "tanzil-transliteration-txt"}[role]
	hash := fmt.Sprintf("%x", sha256.Sum256(body.Bytes()))
	source := catalog.Source{ID: "synthetic-quran-" + role, Title: "SYNTHETIC " + role + " structural fixture", Kind: "quran", Provider: "Invented test provider", Status: "conditional", Languages: []string{"en"}}
	source.Rights.Permissions = rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "allow"}
	source.Quran = &catalog.QuranSource{EditionID: "synthetic-quran-" + role, Role: role, Format: format, Version: revision, SHA256: hash, Bytes: int64(body.Len()), MaxBytes: 4 << 20, Qualified: true, Synthetic: true, Conventions: "SYNTHETIC 114/6236 structural fixture; no religious quotation", Notice: "SYNTHETIC TEST DATA; application ISC licence applies only to these invented records"}
	if role == "translation" {
		source.Translators = []string{"SYNTHETIC test translator"}
	}
	return Dataset{source, body.Bytes(), records}
}

// Write stores a test-owned local artifact with restrictive permissions.
func (d Dataset) Write(t testing.TB) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "synthetic-artifact")
	if err := os.WriteFile(path, d.Body, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
