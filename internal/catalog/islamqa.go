// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/islamqa.go

package catalog

import (
	"fmt"
	"strings"
)

// IslamQALinks identifies the separately authorized factual link catalogue.
const IslamQALinks = "islamqa-info-links"

// IslamQAMetadataScope is the exact affirmative scope for this curated catalogue.
const IslamQAMetadataScope = "Only separately reviewed owner-authored factual descriptions, verified source identity, locators and links; no bulk scraped titles."

// IslamQAReference is a provider locator, independent of local corpus versions.
type IslamQAReference struct{ Language, Number string }

// Valid checks the exact numeric answer locator and supported languages.
func (r IslamQAReference) Valid() bool {
	if r.Language != "" && r.Language != "ar" && r.Language != "en" {
		return false
	}
	if len(r.Number) == 0 || len(r.Number) > 12 || r.Number[0] == '0' {
		return false
	}
	for _, c := range r.Number {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Path returns the local metadata path for a verified, explicitly selected language.
func (r IslamQAReference) Path() string { return "/fatawa/islamqa/" + r.Language + "/" + r.Number }

// URL is the exact official link format for a verified catalogue record.
func (r IslamQAReference) URL() string {
	return "https://islamqa.info/" + r.Language + "/answers/" + r.Number
}

// ParseIslamQAReference recognizes explicit English and Arabic provider references.
func ParseIslamQAReference(normalized string) (IslamQAReference, bool, error) {
	var ref IslamQAReference
	for _, prefix := range []string{"islamqa.info", "islamqa", "الإسلام سؤال وجواب", "اسلام سؤال وجواب"} {
		if !strings.HasPrefix(normalized, prefix+" ") {
			continue
		}
		parts := strings.Fields(strings.TrimPrefix(normalized, prefix))
		if len(parts) == 2 {
			switch parts[0] {
			case "english", "en", "إنجليزي":
				ref.Language = "en"
			case "arabic", "ar", "عربي":
				ref.Language = "ar"
			default:
				return ref, true, fmt.Errorf("choose English or Arabic for the IslamQA answer")
			}
		}
		if len(parts) >= 1 && len(parts) <= 2 {
			ref.Number = parts[len(parts)-1]
			if ref.Valid() {
				return ref, true, nil
			}
		}
		return ref, true, fmt.Errorf("enter an IslamQA answer number, optionally with a language")
	}
	return ref, false, nil
}
