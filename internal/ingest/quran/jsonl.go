// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/quran/jsonl.go

package quran

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	model "github.com/lex0de/shiapedia/internal/quran"
)

// VersionFor preserves all earlier parser contracts and names the local contract.
func VersionFor(format string) string {
	if format == "tanzil-translation-txt-v1" {
		return "quran-tanzil-translation-v1"
	}
	if format == "shiapedia-quran-jsonl-v1" {
		return "quran-jsonl-v1"
	}
	return ParserVersion
}

// localJSONL reads an authorized keyed translation export without generated notes.
func localJSONL(ctx context.Context, r io.Reader, emit func(model.Verse) error) (string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 256<<10)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		line := scanner.Bytes()
		if !utf8.Valid(line) {
			return "", fmt.Errorf("invalid UTF-8 translation record")
		}
		if err := catalog.ValidateJSON(line); err != nil {
			return "", err
		}
		var record struct {
			Surah      int      `json:"surah"`
			Ayah       int      `json:"ayah"`
			Text       string   `json:"text"`
			Notes      []string `json:"notes"`
			UpstreamID string   `json:"source_id"`
		}
		d := json.NewDecoder(bytes.NewReader(line))
		d.DisallowUnknownFields()
		if err := d.Decode(&record); err != nil {
			return "", err
		}
		if record.UpstreamID == "" || strings.ContainsAny(record.UpstreamID, "\x00\r\n") || len(record.UpstreamID) > 160 || record.Text == "" || len(record.Notes) > 64 {
			return "", fmt.Errorf("missing translation source identity or text")
		}
		if err := emit(model.Verse{Surah: record.Surah, Ayah: record.Ayah, Text: record.Text, Notes: record.Notes, UpstreamID: record.UpstreamID}); err != nil {
			return "", err
		}
	}
	return "", scanner.Err()
}
