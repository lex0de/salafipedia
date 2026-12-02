// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/search/highlight.go

package search

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Snippet contains only contiguous original text and separate truncation flags.
type Snippet struct {
	Before, Match, After        string
	OmittedBefore, OmittedAfter bool
}

type token struct {
	start, end int
	key        string
}

func tokens(text string) []token {
	var out []token
	start := -1
	add := func(end int) {
		if start >= 0 {
			if key := Normalize(text[start:end]); key != "" {
				out = append(out, token{start, end, key})
			}
			start = -1
		}
	}
	for i, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || unicode.Is(unicode.Co, r) {
			if start < 0 {
				start = i
			}
		} else {
			add(i)
		}
	}
	add(len(text))
	return out
}

// Highlight re-matches original byte ranges; snippets never contain search projections.
func Highlight(original, input string, tier int) Snippet {
	if original == "" {
		return Snippet{}
	}
	start, end := 0, 0
	if tier == 1 {
		if i := strings.Index(original, strings.TrimSpace(input)); i >= 0 && strings.TrimSpace(input) != "" {
			start, end = i, i+len(strings.TrimSpace(input))
		}
	} else if tier >= 2 && tier <= 4 && len(original) <= 64<<10 {
		haystack := tokens(original)
		queries := []string{input}
		if tier == 4 {
			queries = Aliases(input)
		}
		for _, query := range queries {
			needle := tokens(query)
			if tier == 3 && len(needle) > 0 {
				needle = needle[:1]
			}
			if len(needle) == 0 {
				continue
			}
			for i := 0; i+len(needle) <= len(haystack); i++ {
				matches := true
				for j, n := range needle {
					if n.key != haystack[i+j].key {
						matches = false
						break
					}
				}
				if matches {
					start, end = haystack[i].start, haystack[i+len(needle)-1].end
					break
				}
			}
			if end > 0 {
				break
			}
		}
	}
	if end > 0 {
		for end < len(original) && end-start <= 2048 {
			r, n := utf8.DecodeRuneInString(original[end:])
			if !unicode.IsMark(r) {
				break
			}
			end += n
		}
		for start > 0 && end-start <= 2048 {
			r, _ := utf8.DecodeRuneInString(original[start:])
			if !unicode.IsMark(r) {
				break
			}
			_, n := utf8.DecodeLastRuneInString(original[:start])
			start -= n
		}
	}
	if end-start > 2048 {
		start, end = 0, 0
	}
	left, right := start, end
	for i := 0; i < 72 && left > 0; i++ {
		_, n := utf8.DecodeLastRuneInString(original[:left])
		left -= n
	}
	budget := 220 - utf8.RuneCountInString(original[left:right])
	for i := 0; i < budget && right < len(original); i++ {
		_, n := utf8.DecodeRuneInString(original[right:])
		right += n
	}
	for left < start {
		r, n := utf8.DecodeRuneInString(original[left:])
		if !unicode.IsMark(r) {
			break
		}
		left += n
	}
	if r, _ := utf8.DecodeRuneInString(original[right:]); right < len(original) && unicode.IsMark(r) {
		// Omit the last incomplete cluster rather than copying an unbounded suffix.
		for right > end {
			last, n := utf8.DecodeLastRuneInString(original[:right])
			right -= n
			if !unicode.IsMark(last) {
				break
			}
		}
	}
	return Snippet{original[left:start], original[start:end], original[end:right], left > 0, right < len(original)}
}

// MetadataTier evaluates only permitted catalogue fields using the same retrieval tiers.
func MetadataTier(original, input, mode string) int {
	if original == "" {
		return 0
	}
	if strings.Contains(original, strings.TrimSpace(input)) && strings.TrimSpace(input) != "" {
		return 1
	}
	if mode == "exact" {
		return 0
	}
	if Highlight(original, input, 2).Match != "" {
		return 2
	}
	needle, haystack := tokens(input), tokens(original)
	if len(needle) > 0 {
		set := make(map[string]bool, len(haystack))
		for _, t := range haystack {
			set[t.key] = true
		}
		all := true
		for _, t := range needle {
			all = all && set[t.key]
		}
		if all {
			return 3
		}
	}
	if mode == "expanded" && Highlight(original, input, 4).Match != "" {
		return 4
	}
	return 0
}
