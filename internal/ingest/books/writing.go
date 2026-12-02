// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/ingest/books/writing.go

package books

import (
	"fmt"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
)

func validateWriting(s catalog.Source, r hadith.Record) error {
	w := r.Writing
	if w == nil || len(w.Credits) == 0 || len(w.Credits) > 32 || len(w.Topics) > 32 || len(w.Number) > 120 || len(w.Hijri) > 128 || len(w.DateLabel) > 256 || len(r.Numbers) != 0 || r.Attribution != "" {
		return fmt.Errorf("invalid writing metadata")
	}
	if strings.TrimSpace(w.Number) != w.Number {
		return fmt.Errorf("invalid source number")
	}
	switch w.Type {
	case "fatwa", "article", "transcript", "lesson-notes", "letter", "treatise", "research":
	default:
		return fmt.Errorf("unknown writing resource type")
	}
	if (w.Type == "fatwa") != (s.Kind == "fatwa") {
		return fmt.Errorf("resource type does not match the source")
	}
	if w.Gregorian != "" {
		if _, err := time.Parse(time.DateOnly, w.Gregorian); err != nil {
			return fmt.Errorf("invalid Gregorian publication date")
		}
	}
	if (w.Type == "transcript" || w.Type == "lesson-notes") != (w.Transcript != nil) {
		return fmt.Errorf("missing or unexpected lesson metadata")
	}
	if t := w.Transcript; t != nil && (t.Revision == "" || len(t.Revision) > 256 || len(t.Series) > 512 || len(t.Session) > 128 || len(t.Timestamp) > 128 || t.Media != "" && !catalog.SafeURL(t.Media) || (t.Status != "verbatim" && t.Status != "edited" && t.Status != "unspecified") || w.Type == "lesson-notes" && t.Status == "verbatim") {
		return fmt.Errorf("invalid lesson provenance")
	}
	credits, topics := map[string]bool{}, map[string]bool{}
	var accountable, institution, signatory bool
	for _, c := range w.Credits {
		key := c.Agent + "/" + c.Role
		if !catalog.ValidID(c.Agent) || credits[key] {
			return fmt.Errorf("invalid or repeated contributor")
		}
		credits[key] = true
		switch c.Role {
		case "author", "speaker":
			accountable = true
		case "institution":
			institution = true
		case "signatory":
			signatory = true
		case "editor", "translator", "compiler", "publisher", "operator":
		default:
			return fmt.Errorf("unknown contributor role")
		}
	}
	if (!accountable && !institution) || signatory && (!institution || w.Type != "fatwa") {
		return fmt.Errorf("missing responsible author or institutional attribution")
	}
	for _, t := range w.Topics {
		key := t.ID + "/" + t.Origin
		if !catalog.ValidID(t.ID) || topics[key] || len(t.Label) > 256 || t.Origin != "editorial" && (t.Origin != "source" || strings.TrimSpace(t.Label) == "") || t.Origin == "editorial" && t.Label != "" {
			return fmt.Errorf("invalid topic and provenance")
		}
		topics[key] = true
	}
	var title bool
	for i, p := range r.Passages {
		baseRole := "body"
		if w.Type == "fatwa" {
			baseRole = "answer"
		}
		switch p.Role {
		case "question":
			if w.Type != "fatwa" {
				return fmt.Errorf("question outside a Q&A resource")
			}
		case "answer", "body":
			if p.Role != baseRole {
				return fmt.Errorf("incorrect original body role")
			}
		case "title":
			if title || len(p.Text) > 512 {
				return fmt.Errorf("invalid source title")
			}
			title = true
		case "heading", "note", "reference", "editorial":
		default:
			return fmt.Errorf("unsupported writing component")
		}
		if i == 0 && (p.Role != baseRole || !p.Permissions.Allows("display")) {
			return fmt.Errorf("first passage must be a displayable %s", baseRole)
		}
	}
	return nil
}

func writingRelationship(kind string) bool {
	switch kind {
	case "translation", "related-question", "alternative-opinion", "explanation", "qualification", "commentary", "revision", "response", "disagreement":
		return true
	}
	return false
}
