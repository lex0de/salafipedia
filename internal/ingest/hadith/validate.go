// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/hadith/validate.go

// Package hadith reads bounded, explicitly identified local JSONL exports.
package hadith

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/lex0de/salafipedia/internal/catalog"
	model "github.com/lex0de/salafipedia/internal/hadith"
)

// ParserVersion changes only when this export contract or integrity rules change.
const ParserVersion = "hadith-jsonl-v1"

// Report binds inventory, complete original records and the source table of contents.
type Report struct {
	Records, Books, Chapters, Notes, Grades, VerifiedMappings, UnresolvedMappings int
	DatasetSHA256, InventorySHA256, HeaderSHA256                                  string
	Coverage                                                                      string
}

// Hash hashes canonical containers while retaining every original string byte.
func Hash(v any) string { b, _ := json.Marshal(v); h := sha256.Sum256(b); return fmt.Sprintf("%x", h) }

func decode(b []byte, out any) error {
	if !utf8.Valid(b) {
		return fmt.Errorf("invalid UTF-8")
	}
	if err := catalog.ValidateJSON(b); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(out)
}

// Validate streams one bounded record at a time and checks the pinned inventory.
// Number gaps and repeated texts are deliberately not treated as missing reports.
func Validate(ctx context.Context, r io.Reader, spec *catalog.HadithSource, source string, emitHeader func(model.Header) error, emit func(model.Record) error) (Report, error) {
	var report Report
	if spec == nil {
		return report, fmt.Errorf("missing hadith specification")
	}
	scanner := bufio.NewScanner(io.LimitReader(r, spec.MaxBytes+1))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	if !scanner.Scan() {
		return report, fmt.Errorf("missing export header")
	}
	var h model.Header
	if err := decode(scanner.Bytes(), &h); err != nil {
		return report, err
	}
	if h.Format != spec.Format || h.CollectionID != spec.CollectionID || h.EditionID != spec.EditionID || h.Language != spec.Language || h.Version != spec.Version || len(h.Sections) > 5000 {
		return report, fmt.Errorf("export edition/header mismatch")
	}
	sections := map[string]model.Section{}
	for i, s := range h.Sections {
		if !catalog.ValidID(s.ID) || s.Position != i+1 || !model.ValidNumber(s.Number) || (s.Arabic == "" && s.English == "") {
			return report, fmt.Errorf("invalid section identity/order")
		}
		if _, ok := sections[s.ID]; ok {
			return report, fmt.Errorf("duplicate section")
		}
		if s.Kind == "book" && s.Parent == "" {
			report.Books++
		} else if p, ok := sections[s.Parent]; s.Kind == "chapter" && ok && p.Kind == "book" {
			report.Chapters++
		} else {
			return report, fmt.Errorf("section ownership mismatch")
		}
		sections[s.ID] = s
	}
	if err := emitHeader(h); err != nil {
		return report, err
	}
	report.HeaderSHA256 = Hash(h)
	report.Coverage = spec.Coverage
	ids := map[string]bool{}
	digest, inventory := sha256.New(), sha256.New()
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if report.Records >= spec.ExpectedRecords {
			return report, fmt.Errorf("unexpected extra record")
		}
		var v model.Record
		if err := decode(scanner.Bytes(), &v); err != nil {
			return report, err
		}
		book, ok := sections[v.Book]
		if !catalog.ValidID(v.ID) || ids[v.ID] || v.Position != report.Records+1 || !ok || book.Kind != "book" || len(v.Numbers) == 0 || len(v.Numbers) > 16 || len(v.Passages) == 0 || len(v.Passages) > 128 || len(v.Relations) > 64 {
			return report, fmt.Errorf("record identity/order/ownership mismatch")
		}
		if v.Chapter != "" {
			chapter, ok := sections[v.Chapter]
			if !ok || chapter.Kind != "chapter" || chapter.Parent != v.Book {
				return report, fmt.Errorf("chapter belongs to another book")
			}
		}
		if v.URL != "" && !catalog.SafeURL(v.URL) {
			return report, fmt.Errorf("unsafe record URL")
		}
		ids[v.ID] = true
		local := map[string]bool{}
		for _, n := range v.Numbers {
			key := n.Scheme + "\x00" + n.Value
			if !catalog.ValidID(n.Scheme) || !model.ValidNumber(n.Value) || local[key] {
				return report, fmt.Errorf("duplicate or malformed numbering")
			}
			local[key] = true
		}
		bodies := 0
		for ordinal, p := range v.Passages {
			if ordinal == 0 && p.Role != "continuous" && p.Role != "isnad" && p.Role != "matn" {
				return report, fmt.Errorf("first passage must be source-identified report text")
			}
			if p.Text == "" || len(p.Text) > 256<<10 || p.SourceID != source || p.Language != spec.Language || p.Permissions.Validate() != nil || !p.Permissions.Allows("fetch", "store") {
				return report, fmt.Errorf("component provenance/permissions invalid")
			}
			switch p.Role {
			case "continuous", "isnad", "matn":
				bodies++
				if !p.Permissions.Allows("display", "index") {
					return report, fmt.Errorf("body requires display/index permission")
				}
			case "note":
				report.Notes++
			case "narrator":
			case "grade":
				report.Grades++
				if p.Verification != "verified" && p.Verification != "unverified" {
					return report, fmt.Errorf("grade verification missing")
				}
				if p.Revision == "" || p.Verification == "verified" && (p.Scholar == "" || p.Work == "" || p.Reference == "") {
					return report, fmt.Errorf("grade attribution incomplete")
				}
			default:
				return report, fmt.Errorf("unsupported passage role")
			}
		}
		if bodies == 0 {
			return report, fmt.Errorf("missing original report body")
		}
		for _, rel := range v.Relations {
			if !catalog.ValidID(rel.TargetVersion) || rel.Evidence == "" || (rel.Kind != "translation" && rel.Kind != "parallel" && rel.Kind != "related" && rel.Kind != "unresolved") || rel.Kind == "translation" && !rel.Verified {
				return report, fmt.Errorf("unverified translation mapping")
			}
			if rel.Verified {
				report.VerifiedMappings++
			} else {
				report.UnresolvedMappings++
			}
		}
		if err := emit(v); err != nil {
			return report, err
		}
		report.Records++
		fmt.Fprintf(digest, "%s\x00%s\n", v.ID, Hash(v))
		fmt.Fprintln(inventory, v.ID)
	}
	if err := scanner.Err(); err != nil {
		return report, err
	}
	report.DatasetSHA256 = fmt.Sprintf("%x", digest.Sum(nil))
	report.InventorySHA256 = fmt.Sprintf("%x", inventory.Sum(nil))
	if report.Records != spec.ExpectedRecords || report.InventorySHA256 != spec.InventorySHA256 {
		return report, fmt.Errorf("edition inventory mismatch; gaps cannot be inferred from numeric sequences")
	}
	return report, ctx.Err()
}
