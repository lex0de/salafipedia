// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/quran/quran.go

// Package quran defines explicit Hafs keys and attributed surah metadata.
package quran

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/lex0de/salafipedia/internal/search"
)

//go:embed data/surahs.json
var metadata []byte

// Surah names and classifications are Tanzil metadata assertions, not new verdicts.
type Surah struct {
	Number, Count                          int
	Arabic, Latin, English, Classification string
}

// Catalogue returns independent, canonically ordered metadata with count checks.
func Catalogue() ([]Surah, error) {
	var source struct{ Surahs []Surah }
	if err := json.Unmarshal(metadata, &source); err != nil {
		return nil, err
	}
	count := 0
	for i, s := range source.Surahs {
		if s.Number != i+1 || s.Count < 1 || s.Arabic == "" {
			return nil, fmt.Errorf("invalid embedded surah metadata")
		}
		count += s.Count
	}
	if len(source.Surahs) != 114 || count != 6236 {
		return nil, fmt.Errorf("invalid Hafs cardinality")
	}
	return source.Surahs, nil
}

// Verse contains exact supplied strings. Header is an unnumbered source field.
type Verse struct {
	Surah, Ayah              int
	Text, Header, UpstreamID string
	Notes                    []string
}

// Key is stable across independent editions using the same numbering scheme.
func (v Verse) Key() string { return fmt.Sprintf("%d:%d", v.Surah, v.Ayah) }

// Reference represents a surah, a verse, or a valid same-surah range.
type Reference struct {
	Surah, First, Last int
	Choices            []Surah
}

// Path never silently includes or changes an edition revision.
func (r Reference) Path() string {
	if r.First == 0 {
		return fmt.Sprintf("/quran/%d", r.Surah)
	}
	if r.First == r.Last {
		return fmt.Sprintf("/quran/%d/%d", r.Surah, r.First)
	}
	return fmt.Sprintf("/quran/%d?from=%d&to=%d", r.Surah, r.First, r.Last)
}

// Resolve recognizes exact verified names and explicit curated spelling aliases.
// The bool distinguishes a malformed reference from ordinary lexical input.
func Resolve(input string) (Reference, bool, error) {
	var r Reference
	if len(input) > 1024 {
		return r, false, nil
	}
	text := strings.TrimSpace(search.Normalize(input))
	explicit := false
	for _, prefix := range []string{"quran ", "qur'an ", "القرآن "} {
		if strings.HasPrefix(text, prefix) {
			explicit = true
		}
		text = strings.TrimPrefix(text, prefix)
	}
	surahs, err := Catalogue()
	if err != nil {
		return r, false, err
	}
	left, right, colon := strings.Cut(text, ":")
	if colon {
		r.Surah, err = strconv.Atoi(left)
		if err != nil {
			if !explicit {
				return r, false, nil
			}
			return r, true, fmt.Errorf("invalid Quran surah")
		}
	} else if n, e := strconv.Atoi(text); e == nil {
		r.Surah = n
	} else {
		fields := strings.Fields(text)
		if len(fields) == 0 {
			return r, false, nil
		}
		name := text
		if len(fields) > 1 {
			if _, e := strconv.Atoi(strings.Split(fields[len(fields)-1], "-")[0]); e == nil {
				right = fields[len(fields)-1]
				name = strings.Join(fields[:len(fields)-1], " ")
			}
		}
		key := aliasKey(name)
		for _, s := range surahs {
			if key == aliasKey(s.Arabic) || key == aliasKey(s.Latin) || key == aliasKey(s.English) {
				r.Choices = append(r.Choices, s)
			}
		}
		// Owner-requested spelling aliases for the same verified surah identity.
		if key == "albaqarah" {
			r.Choices = []Surah{surahs[1]}
		}
		if key == "alfatihah" {
			r.Choices = []Surah{surahs[0]}
		}
		if len(r.Choices) == 0 {
			return r, false, nil
		}
		if len(r.Choices) > 1 {
			return r, true, nil
		}
		r.Surah = r.Choices[0].Number
		r.Choices = nil
	}
	if r.Surah < 1 || r.Surah > 114 {
		return r, true, fmt.Errorf("surah must be between 1 and 114")
	}
	if right != "" {
		first, last, rangeFound := strings.Cut(right, "-")
		r.First, err = strconv.Atoi(first)
		if err != nil {
			return r, true, fmt.Errorf("invalid ayah")
		}
		r.Last = r.First
		if rangeFound {
			r.Last, err = strconv.Atoi(last)
			if err != nil {
				return r, true, fmt.Errorf("invalid ayah range")
			}
		}
		if r.First < 1 || r.Last < r.First || r.Last > surahs[r.Surah-1].Count {
			return r, true, fmt.Errorf("ayah range outside this surah")
		}
	} else if colon {
		return r, true, fmt.Errorf("ayah is required after colon")
	}
	return r, true, nil
}

func aliasKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '\'' || r == '’' {
			return -1
		}
		return r
	}, search.Normalize(s))
}
