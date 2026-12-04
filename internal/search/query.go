// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/search/query.go

// Package search compiles bounded literal queries and separate Unicode projections.
package search

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// NormalizerVersion identifies reproducible derived fields, never display text.
const NormalizerVersion = "conservative-v1"

// Normalize preserves hamzah, maddah, waslah, ayn and distinct Arabic letters.
func Normalize(original string) string {
	// Repair invalid bytes only in the derived form. Acquisition and queries
	// reject invalid UTF-8; this also makes the pure function stable under fuzzing.
	if !utf8.ValidString(original) {
		original = strings.ToValidUTF8(original, "\uFFFD")
	}
	var result strings.Builder
	latin := false
	for _, c := range norm.NFD.String(original) {
		switch {
		case c == '\u0640', arabicMark(c):
			continue
		case unicode.IsMark(c) && latin:
			continue
		case c >= '\u0660' && c <= '\u0669':
			c = '0' + c - '\u0660'
		case c >= '\u06f0' && c <= '\u06f9':
			c = '0' + c - '\u06f0'
		case c == '\u2018', c == '\u2019', c == '\u02bc':
			c = '\''
		}
		if !unicode.IsMark(c) {
			latin = unicode.In(c, unicode.Latin)
		}
		result.WriteRune(unicode.ToLower(c))
	}
	return norm.NFC.String(result.String())
}

func arabicMark(c rune) bool {
	return c >= '\u0610' && c <= '\u061a' || c >= '\u064b' && c <= '\u0652' || c == '\u0670' || c >= '\u06d6' && c <= '\u06dc' || c >= '\u06df' && c <= '\u06e4' || c >= '\u06e7' && c <= '\u06e8' || c >= '\u06ea' && c <= '\u06ed'
}

// Query is constructed only by Compile. Expressions contain escaped literals.
type Query struct {
	Expression, Phrase, Expansion, Original, Mode, Edition, Corpus string
	Corpora                                                        []string
	Tier                                                           int
	Strict                                                         bool
	Filters
}

// Filters retains explicit grading authority rather than inventing authenticity.
type Filters struct {
	Comparative                                                            bool
	Collection, Book, Chapter, Language, Narrator, Scholar, Grade, Context string
	Author, Work, Subject, Volume, Section                                 string
	Source, Institution, Resource, Field                                   string
}

// Validate rejects unsupported identities and authority-free grading filters.
func (f Filters) Validate() error {
	switch f.Resource {
	case "", "article", "transcript", "lesson-notes", "letter", "treatise", "research", "fatwa":
	default:
		return fmt.Errorf("invalid resource type")
	}
	if f.Field != "" && f.Field != "question" && f.Field != "answer" {
		return fmt.Errorf("invalid writing field")
	}
	for _, s := range []string{f.Collection, f.Book, f.Chapter, f.Context, f.Author, f.Work, f.Subject, f.Volume, f.Section, f.Source, f.Institution} {
		if s != "" && (len(s) > 160 || strings.ContainsAny(s, "/\\\x00\r\n")) {
			return fmt.Errorf("invalid hadith filter")
		}
	}
	if f.Language != "" && f.Language != "ar" && f.Language != "en" && f.Language != "fa" && f.Language != "ar-Latn" && f.Language != "mul" {
		return fmt.Errorf("invalid language filter")
	}
	for _, s := range []string{f.Narrator, f.Scholar, f.Grade} {
		if !utf8.ValidString(s) || len(s) > 256 || strings.ContainsAny(s, "\x00\r\n") {
			return fmt.Errorf("invalid attribution filter")
		}
	}
	if f.Grade != "" && f.Scholar == "" {
		return fmt.Errorf("grade filtering requires a named grading scholar")
	}
	return nil
}

// Compile supports ANDed words, or a single original literal exact phrase.
// User operators, column names, prefixes and quotes never become FTS syntax.
func Compile(input, mode string) (Query, error) {
	q := Query{Original: strings.TrimSpace(input), Mode: mode}
	if mode != "normalized" && mode != "exact" && mode != "expanded" {
		return q, fmt.Errorf("unknown search mode")
	}
	if !utf8.ValidString(input) || utf8.RuneCountInString(input) > 256 {
		return q, fmt.Errorf("use at most 256 valid UTF-8 characters")
	}
	for _, c := range input {
		if unicode.IsControl(c) {
			return q, fmt.Errorf("control characters are not allowed")
		}
	}
	quote := func(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
	containsTerm := func(s string) bool {
		for _, c := range s {
			if unicode.IsLetter(c) || unicode.IsNumber(c) {
				return true
			}
		}
		return false
	}
	if !containsTerm(input) {
		return q, fmt.Errorf("enter a word or reference")
	}
	if mode == "exact" {
		q.Expression = quote(q.Original)
		return q, nil
	}
	terms := strings.Fields(Normalize(input))
	if len(terms) > 16 {
		return q, fmt.Errorf("use at most 16 search terms")
	}
	parts := make([]string, 0, len(terms))
	for _, term := range terms {
		if containsTerm(term) {
			parts = append(parts, quote(term))
		}
	}
	if len(parts) == 0 {
		return q, fmt.Errorf("enter a searchable term")
	}
	q.Expression = "normalized : (" + strings.Join(parts, " AND ") + ")"
	q.Phrase = "normalized : " + quote(Normalize(q.Original))
	q.Expansion = "aliases : " + quote(Normalize(q.Original))
	if mode == "expanded" {
		var alternatives []string
		for _, alias := range Aliases(q.Original) {
			alternatives = append(alternatives, "normalized : "+quote(Normalize(alias)))
		}
		alternatives = append(alternatives, "aliases : "+quote(Normalize(q.Original)))
		q.Expansion = strings.Join(alternatives, " OR ")
	}
	return q, nil
}

// TierLabel distinguishes retrieval relevance from the matched field.
func TierLabel(tier int) string {
	switch tier {
	case 1:
		return "Exact original phrase"
	case 2:
		return "Normalized phrase"
	case 3:
		return "All terms"
	case 4:
		return "Curated alias"
	default:
		return "Classification"
	}
}
