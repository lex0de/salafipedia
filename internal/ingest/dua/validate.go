// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/dua/validate.go

// Package dua validates the typed portions of the shared local JSONL contract.
package dua

import (
	"errors"

	"github.com/lex0de/shiapedia/internal/hadith"
)

// Record checks source attribution and each typed field before staging.
func Record(v hadith.Record, language string) error {
	switch v.Attribution {
	case "quranic", "prophetic", "transmitted", "compiler", "editorial", "unknown":
	default:
		return errors.New("missing attribution kind")
	}
	body := map[string]string{"ar": "arabic", "en": "translation", "fa": "translation", "ar-Latn": "transliteration"}[language]
	if len(v.Passages) == 0 || v.Passages[0].Role != body || body == "" {
		return errors.New("missing independently attributed edition body")
	}
	for i, p := range v.Passages {
		switch p.Role {
		case body:
			if i != 0 || !p.Permissions.Allows("display", "index") {
				return errors.New("invalid edition body")
			}
		case "chapter-title", "note", "virtue", "grade":
			if p.Role == "grade" && (p.Scholar == "" || p.Work == "" || p.Reference == "" || p.Revision == "" || p.Verification != "verified" && p.Verification != "unverified") {
				return errors.New("missing grading attribution")
			}
			if p.Role == "virtue" && p.Reference == "" {
				return errors.New("missing source of virtue")
			}
		case "context", "repetition", "reference":
			if p.Detail == nil {
				return errors.New("missing typed evidence")
			}
		default:
			return errors.New("unknown dua component")
		}
		if p.Detail != nil {
			if err := p.Detail.Validate(p.Role); err != nil {
				return err
			}
		}
	}
	for _, r := range v.Relations {
		if !r.Verified || (r.Kind != "translation" && r.Kind != "transliteration") {
			return errors.New("unverified edition mapping")
		}
	}
	return nil
}
