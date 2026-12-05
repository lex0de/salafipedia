// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/validate.go

// Package ingest owns bounded acquisition and reproducible import evidence.
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	parser "github.com/lex0de/shiapedia/internal/ingest/quran"
	"github.com/lex0de/shiapedia/internal/quran"
)

// Report contains no religious bodies. Hashes bind exact parsed fields and keys.
type Report struct {
	RunID, SourceID, EditionID, Version, ArtifactSHA256, ParserVersion, RegistrySHA256 string
	ArtifactBytes                                                                      int64
	Records, Surahs, NoteBlocks, Headers                                               int
	Counts                                                                             []int
	DatasetSHA256, FrontMatterSHA256                                                   string
	Samples                                                                            map[string]string
	Valid                                                                              bool
	Error                                                                              string
	Warnings                                                                           []string
	Diff                                                                               Diff
}

// Diff separates changed originals, notes, headings and edition metadata.
type Diff struct {
	Added, Removed, ChangedText, ChangedNotes, ChangedHeaders                   int
	MetadataChanged                                                             bool
	AddedKeys, RemovedKeys, ChangedTextKeys, ChangedNoteKeys, ChangedHeaderKeys []string
}

// Hash hashes exact UTF-8 bytes or canonical record containers, never display normalization.
func Hash(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

// RecordHash binds each explicit key, original, heading, notes and source ID.
func RecordHash(v quran.Verse) string { b, _ := json.Marshal(v); return Hash(b) }

type validator struct {
	counts     []int
	expected   []quran.Surah
	last       int
	digest     hash.Hash
	report     *Report
	basmalah   string
	ordinary   int
	sampleKeys map[string]bool
	spec       *catalog.QuranSource
}

// Validate streams the parser once and checks the complete explicit Hafs keyspace.
func Validate(ctx context.Context, r io.Reader, spec *catalog.QuranSource, report *Report, emit func(quran.Verse) error) (string, error) {
	if spec == nil {
		return "", fmt.Errorf("missing qualified edition specification")
	}
	surahs, err := quran.Catalogue()
	if err != nil {
		return "", err
	}
	v := validator{counts: make([]int, 114), expected: surahs, digest: sha256.New(), report: report, spec: spec, sampleKeys: map[string]bool{}}
	report.Samples = map[string]string{}
	for _, key := range []string{"1:1", "1:2", "1:6", "1:7", "2:255", "9:1", "27:30", "112:1", "112:2", "112:3", "112:4", "114:6"} {
		v.sampleKeys[key] = true
	}
	front, err := parser.Parse(ctx, r, spec.Format, func(record quran.Verse) error {
		if err := v.add(record); err != nil {
			return err
		}
		return emit(record)
	})
	report.Counts = v.counts
	report.Records = v.last
	report.FrontMatterSHA256 = Hash([]byte(front))
	report.DatasetSHA256 = hex.EncodeToString(v.digest.Sum(nil))
	for _, count := range v.counts {
		if count > 0 {
			report.Surahs++
		}
	}
	if err != nil {
		return front, err
	}
	for i, s := range surahs {
		if v.counts[i] != s.Count {
			return front, fmt.Errorf("surah %d: got %d numbered ayat, expected %d", s.Number, v.counts[i], s.Count)
		}
	}
	if v.last != 6236 || report.Surahs != 114 {
		return front, fmt.Errorf("complete edition requires 114 surahs and 6236 numbered ayat")
	}
	if spec.Role == "arabic" && v.ordinary != 112 {
		return front, fmt.Errorf("Tanzil edition requires 112 explicit unnumbered basmalah headings")
	}
	if !spec.Synthetic {
		if spec.Format == "tanzil-translation-txt-v1" && (!strings.Contains(front, "Translator: Ali Quli Qarai") || !strings.Contains(front, "ID: en.qarai") || !strings.Contains(front, "Last Update: April 11, 2022") || spec.Version != "2022-04-11") {
			return front, fmt.Errorf("Tanzil Qarai edition notice mismatch")
		}
		if spec.Format == "tanzil-xml" && (!strings.Contains(front, "Uthmani, Version "+spec.Version) || !strings.Contains(front, "Tanzil Project")) {
			return front, fmt.Errorf("Tanzil edition/version notice mismatch")
		}
		if spec.Format == "quranenc-csv" && (!strings.Contains(front, "english_hilali_khan") || !strings.Contains(front, "v"+spec.Version+"-csv.1")) {
			return front, fmt.Errorf("QuranEnc edition/version notice mismatch")
		}
	}
	report.Valid = true
	if spec.Format == "tanzil-translation-txt-v1" {
		report.Warnings = append(report.Warnings, "Structural validation does not independently assess translation accuracy. Exact source-fidelity evidence and applicable publication authorization are required.")
	} else {
		report.Warnings = append(report.Warnings, "Structural validation does not certify religious accuracy; exact-artifact human review and publication authorization remain required.")
	}
	return front, nil
}

func (v *validator) add(record quran.Verse) error {
	if record.Surah < 1 || record.Surah > 114 || record.Ayah < 1 || record.Ayah > v.expected[record.Surah-1].Count {
		return fmt.Errorf("unexpected Quran key %d:%d", record.Surah, record.Ayah)
	}
	index := record.Ayah
	for i := 0; i < record.Surah-1; i++ {
		index += v.expected[i].Count
	}
	if index != v.last+1 {
		return fmt.Errorf("duplicate, missing or out-of-order explicit key %s", record.Key())
	}
	fields := append([]string{record.Text, record.Header}, record.Notes...)
	if record.Text == "" || len(record.Notes) > 128 {
		return fmt.Errorf("missing text or excessive notes at %s", record.Key())
	}
	for _, text := range fields {
		if !utf8.ValidString(text) || len(text) > 1<<20 {
			return fmt.Errorf("invalid UTF-8 or oversized field at %s", record.Key())
		}
	}
	if v.spec.Role == "arabic" {
		if record.Surah == 1 && record.Ayah == 1 {
			v.basmalah = record.Text
		}
		expectsHeader := record.Ayah == 1 && record.Surah != 1 && record.Surah != 9
		if expectsHeader {
			if record.Header == "" {
				return fmt.Errorf("missing explicit basmalah heading at %s", record.Key())
			}
			if record.Header != v.basmalah {
				v.report.Warnings = append(v.report.Warnings, "Source-supplied basmalah heading differs from 1:1 at "+record.Key()+"; retained exactly, requires review")
			}
			v.ordinary++
		} else if record.Header != "" {
			return fmt.Errorf("unexpected unnumbered heading at %s", record.Key())
		}
		if record.Surah == 27 && record.Ayah == 30 && !strings.Contains(record.Text, v.basmalah) {
			return fmt.Errorf("27:30 does not retain the numbered basmalah occurrence")
		}
	}
	if record.Header != "" {
		v.report.Headers++
	}
	v.report.NoteBlocks += len(record.Notes)
	hash := RecordHash(record)
	if _, err := io.WriteString(v.digest, record.Key()+"\x00"+hash+"\n"); err != nil {
		return err
	}
	if v.sampleKeys[record.Key()] {
		v.report.Samples[record.Key()] = hash
	}
	v.last = index
	v.counts[record.Surah-1]++
	return nil
}
