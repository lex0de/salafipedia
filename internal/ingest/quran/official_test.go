// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/quran/official_test.go

package quran_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	parser "github.com/lex0de/salafipedia/internal/ingest/quran"
	"github.com/lex0de/salafipedia/internal/quran"
)

// TestOfficialExportComparisons is an opt-in offline check against independently
// acquired official exports/API responses. It never fetches or approves content.
func TestOfficialExportComparisons(t *testing.T) {
	dir := os.Getenv("SALAFIPEDIA_QURAN_VALIDATION_DIR")
	if dir == "" {
		t.Skip("official private comparison files not configured")
	}
	load := func(name, format string) map[string]quran.Verse {
		t.Helper()
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		records := map[string]quran.Verse{}
		_, parseErr := parser.Parse(context.Background(), file, format, func(v quran.Verse) error {
			if _, exists := records[v.Key()]; exists {
				return fmt.Errorf("duplicate %s", v.Key())
			}
			records[v.Key()] = v
			return nil
		})
		closeErr := file.Close()
		if parseErr != nil || closeErr != nil {
			t.Fatal(parseErr, closeErr)
		}
		if len(records) != 6236 {
			t.Fatal(name, "records", len(records))
		}
		return records
	}
	arabic := load("tanzil-uthmani.xml", "tanzil-xml")
	english := load("hilali-khan-complete.csv", "quranenc-csv")
	file, err := os.Open(filepath.Join(dir, "tanzil-uthmani.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	compared := 0
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			t.Fatal("invalid official TXT row")
		}
		key := parts[0] + ":" + parts[1]
		v, ok := arabic[key]
		if !ok {
			t.Fatal("unmatched TXT key", key)
		}
		expected := v.Text
		if v.Header != "" {
			expected = v.Header + " " + v.Text
		}
		if expected != parts[2] {
			t.Fatal("official XML/TXT differ at", key)
		}
		compared++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if compared != 6236 {
		t.Fatal("TXT comparison count", compared)
	}
	for _, key := range []string{"1:1", "1:2", "1:6", "1:7", "2:255", "9:1", "27:30", "112:1", "112:2", "112:3", "112:4", "114:6"} {
		v := english[key]
		bytes, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("quranenc-%d-%d.json", v.Surah, v.Ayah)))
		if err != nil {
			t.Fatal(err)
		}
		var response struct {
			Result struct{ ID, Sura, Aya, Translation, Footnotes string }
		}
		if err := json.Unmarshal(bytes, &response); err != nil {
			t.Fatal(err)
		}
		actual := response.Result
		if actual.ID != v.UpstreamID || actual.Sura != strconv.Itoa(v.Surah) || actual.Aya != strconv.Itoa(v.Ayah) || actual.Translation != v.Text || actual.Footnotes != strings.Join(v.Notes, "") {
			t.Fatal("official CSV/API original field mismatch at", key)
		}
	}
	t.Log("6236 explicit-key Tanzil XML/TXT comparisons and 12 QuranEnc CSV/API translation-and-note comparisons passed without text normalization")
}
