// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/translation_test.go

package store

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/ingest/ingesttest"
)

func TestIndependentPersianTranslationRoundTrip(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	d := ingesttest.Build(t, "translation", "1.0")
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	for _, v := range d.Records {
		if err := encoder.Encode(struct {
			Surah int      `json:"surah"`
			Ayah  int      `json:"ayah"`
			Text  string   `json:"text"`
			Notes []string `json:"notes"`
			ID    string   `json:"source_id"`
		}{v.Surah, v.Ayah, v.Text, v.Notes, v.UpstreamID}); err != nil {
			t.Fatal(err)
		}
	}
	d.Body = raw.Bytes()
	d.Source.Quran.Format = "shiapedia-quran-jsonl-v1"
	d.Source.Quran.SHA256 = ingest.Hash(d.Body)
	d.Source.Quran.Bytes = int64(len(d.Body))
	d.Source.Editions = []catalog.Edition{{ID: d.Source.Quran.EditionID, Language: "fa"}}
	run := stageFixture(t, s, r, d, false)
	if run.ParserVersion != "quran-jsonl-v1" {
		t.Fatal(run.ParserVersion)
	}
	approveFixture(t, s, r, d, run)
	if err := s.PromoteImport(t.Context(), run.ID, d.Source, r.Hash); err != nil {
		t.Fatal(err)
	}
	texts, err := s.QuranRead(t.Context(), 112, 1, 4, d.Source.Quran.EditionID, "release-"+run.ID)
	if err != nil || len(texts) != 4 || texts[0].Language != "fa" {
		t.Fatal(len(texts), err)
	}
	if err := s.Verify(t.Context()); err != nil {
		t.Fatal(err)
	}
}
