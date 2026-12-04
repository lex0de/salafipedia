// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/books/semantic.go

package books

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/quran"
)

// SemanticLocator retains source-attested categories and edition-specific numbers.
// It is part of the immutable import record and exact editorial review digest.
type SemanticLocator struct {
	Kind           string   `json:"kind"`
	Locator        string   `json:"locator"`
	FirstSurah     int      `json:"first_surah,omitempty"`
	FirstAyah      int      `json:"first_ayah,omitempty"`
	LastSurah      int      `json:"last_surah,omitempty"`
	LastAyah       int      `json:"last_ayah,omitempty"`
	Occasions      []string `json:"occasions,omitempty"`
	Classification string   `json:"classification,omitempty"`
	Evidence       string   `json:"evidence"`
}

// Validate checks genuine verse keys and bounded explicit attribution.
func (s *SemanticLocator) Validate() error {
	if s == nil {
		return nil
	}
	if !slices.Contains([]string{"tafsir", "sermon", "letter", "saying", "supplication", "ziyarat", "ruling"}, s.Kind) || strings.TrimSpace(s.Locator) == "" || len(s.Locator) > 160 || strings.TrimSpace(s.Evidence) == "" || len(s.Evidence) > 4096 || !utf8.ValidString(s.Evidence+s.Locator) || strings.ContainsAny(s.Locator, "\x00\r\n") {
		return fmt.Errorf("invalid source-attested locator")
	}
	if len(s.Occasions) > 24 {
		return fmt.Errorf("too many devotional occasions")
	}
	for _, o := range s.Occasions {
		if !slices.Contains([]string{"daily", "thursday-evening", "friday", "ramadan", "laylat-al-qadr", "muharram", "ashura", "arbaeen", "rajab", "shaban"}, o) {
			return fmt.Errorf("unknown devotional occasion")
		}
	}
	if s.Classification != "" && (s.Kind != "ruling" || !slices.Contains([]string{"fatwa", "obligatory-precaution", "recommended-precaution", "recommended", "prohibited", "permissible", "disliked", "context-specific"}, s.Classification)) {
		return fmt.Errorf("unattested ruling category")
	}
	if s.Kind != "supplication" && s.Kind != "ziyarat" && len(s.Occasions) > 0 {
		return fmt.Errorf("occasion outside devotional text")
	}
	if s.Kind == "tafsir" {
		catalogue, err := quran.Catalogue()
		if err != nil {
			return err
		}
		if s.FirstSurah < 1 || s.LastSurah > 114 || s.LastSurah < s.FirstSurah || s.FirstAyah < 1 || s.LastAyah < 1 || s.FirstAyah > catalogue[s.FirstSurah-1].Count || s.LastAyah > catalogue[s.LastSurah-1].Count || s.FirstSurah == s.LastSurah && s.LastAyah < s.FirstAyah {
			return fmt.Errorf("invalid tafsir verse range")
		}
	} else if s.FirstSurah != 0 || s.LastSurah != 0 || s.FirstAyah != 0 || s.LastAyah != 0 {
		return fmt.Errorf("verse range outside tafsir")
	}
	return nil
}
