// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/dossiers/model.go

// Package dossiers defines the portable editorial dossier format.
package dossiers

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
)

// MaxFileBytes bounds the private authoring input.
const MaxFileBytes = 512 << 10

// MaxEvidence bounds the number of independent cited components per revision.
const MaxEvidence = 96

// Input is the complete editorial input to one immutable dossier revision.
type Input struct {
	Schema      int       `json:"schema"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Arabic      string    `json:"arabic_title,omitempty"`
	Language    string    `json:"language"`
	Author      string    `json:"editorial_author"`
	Kind        string    `json:"kind"`
	Question    string    `json:"question"`
	Attribution string    `json:"claim_attribution,omitempty"`
	Scope       string    `json:"scope"`
	Limitations string    `json:"limitations"`
	Contested   bool      `json:"contested,omitempty"`
	Topics      []string  `json:"topics"`
	Sections    []Section `json:"sections"`
}

// Section contains editorial prose and ordered evidence selections.
type Section struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Editorial string     `json:"editorial,omitempty"`
	Evidence  []Evidence `json:"evidence,omitempty"`
}

// Evidence identifies one exact local passage or one checked external catalogue record.
type Evidence struct {
	Target
	Relation     string `json:"relation"`
	Reason       string `json:"reason"`
	Context      string `json:"context"`
	Excerpt      *Range `json:"excerpt,omitempty"`
	ContextRange *Range `json:"context_range,omitempty"`
}

// Target binds a citation to an immutable version and a passage ordinal.
type Target struct {
	Citation string `json:"citation,omitempty"`
	Version  string `json:"version,omitempty"`
	Ordinal  *int   `json:"ordinal,omitempty"`
	External string `json:"external,omitempty"`
}

// Range is a contiguous UTF-8 byte range, with an exclusive end.
type Range struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Topic supplies an editorial navigation label shared by dossier validation and browsing.
type Topic struct{ ID, Title, Arabic string }

// Topics returns the established bilingual navigation vocabulary.
func Topics() []Topic {
	return []Topic{
		{"adl", "Divine justice", "العدل"}, {"nubuwwah", "Prophethood", "النبوة"},
		{"imamah", "Imamah", "الإمامة"}, {"maad", "Resurrection", "المعاد"},
		{"salah", "Salah", "الصلاة"}, {"sawm", "Sawm", "الصوم"}, {"zakah", "Zakah", "الزكاة"},
		{"khums", "Khums", "الخمس"}, {"hajj", "Hajj", "الحج"}, {"jihad", "Jihad", "الجهاد"},
		{"amr-bil-maruf", "Enjoining the good", "الأمر بالمعروف"},
		{"nahy-an-al-munkar", "Forbidding wrong", "النهي عن المنكر"},
		{"tawalla", "Tawalla", "التولي"}, {"tabarra", "Tabarra", "التبري"},
		{"irfan", "Irfan", "العرفان"}, {"philosophy", "Islamic philosophy", "الفلسفة الإسلامية"},
		{"akhlaq", "Akhlaq", "الأخلاق"}, {"rijal", "Rijal", "علم الرجال"},
		{"taqlid", "Taqlid", "التقليد"}, {"ijtihad", "Ijtihad", "الاجتهاد"},
		{"ihtiyat", "Precaution", "الاحتياط"}, {"ziyarat", "Ziyarat", "الزيارات"},
		{"tawhid", "Tawhid", "التوحيد"}, {"aqidah", "Aqidah", "العقيدة"},
		{"iman", "Iman", "الإيمان"}, {"sunnah", "Sunnah", "السنة"},
		{"manhaj", "Manhaj", "المنهج"}, {"fiqh", "Fiqh", "الفقه"},
		{"usul-al-fiqh", "Usul al-Fiqh", "أصول الفقه"}, {"hadith-sciences", "Hadith sciences", "علوم الحديث"},
		{"ibadah", "Worship", "العبادة"}, {"religious-innovations", "Religious innovations", "البدع"},
		{"seeking-knowledge", "Seeking knowledge", "طلب العلم"}, {"adab", "Adab", "الأدب"},
		{"tazkiyah", "Tazkiyah", "التزكية"}, {"comparative-theology", "Comparative theology", "مقارنة العقائد"},
	}
}

// Read parses one bounded, strict UTF-8 authoring document.
func Read(r io.Reader) (Input, error) {
	var d Input
	raw, err := io.ReadAll(io.LimitReader(r, MaxFileBytes+1))
	if err != nil {
		return d, err
	}
	if len(raw) > MaxFileBytes || !utf8.Valid(raw) {
		return d, errors.New("oversized or invalid UTF-8 dossier")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&d); err != nil {
		return d, err
	}
	if err = dec.Decode(new(json.RawMessage)); err != io.EOF {
		return d, errors.New("expected exactly one dossier document")
	}
	return d, d.Validate()
}

// Slug checks compact lowercase identities used in dossier and section routes.
func Slug(s string) bool { return catalog.ValidID(s) && len(s) <= 64 }

// Text checks bounded editorial text while leaving its original wording intact.
func Text(s string, max int, optional bool) bool {
	return utf8.ValidString(s) && len(s) <= max && ((optional && s == "") || strings.TrimSpace(s) != "") &&
		!strings.ContainsRune(s, utf8.RuneError) && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' ||
			r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
	})
}

// Validate checks editorial structure. Source resolution is a separate step.
func (d Input) Validate() error {
	if d.Schema != 1 || !Slug(d.Slug) || !slices.Contains([]string{"ar", "en", "fa", "mul"}, d.Language) || !slices.Contains([]string{"question", "attributed-claim"}, d.Kind) {
		return errors.New("invalid dossier schema, slug, language or question type")
	}
	if !Text(d.Title, 300, false) || !Text(d.Arabic, 300, true) || !Text(d.Author, 200, false) || !Text(d.Question, 4000, false) ||
		!Text(d.Scope, 6000, false) || !Text(d.Limitations, 6000, false) || !Text(d.Attribution, 3000, d.Kind == "question") ||
		d.Kind == "question" && d.Attribution != "" {
		return errors.New("invalid or missing dossier editorial fields")
	}
	if len(d.Topics) == 0 || len(d.Topics) > 12 || len(d.Sections) == 0 || len(d.Sections) > 24 {
		return errors.New("provide 1–12 topics and 1–24 sections")
	}
	seen := map[string]bool{}
	allowed := Topics()
	for _, id := range d.Topics {
		if seen[id] || !slices.ContainsFunc(allowed, func(t Topic) bool { return t.ID == id }) {
			return errors.New("unknown or duplicate editorial topic")
		}
		seen[id] = true
	}
	clear(seen)
	total := 0
	for _, s := range d.Sections {
		if !Slug(s.ID) || seen[s.ID] || !Text(s.Title, 300, false) || !Text(s.Editorial, 8000, true) ||
			!slices.Contains([]string{"question", "claim", "background", "quran", "hadith", "early-scholars", "classical", "contemporary", "responses", "counterpositions", "observations", "limitations", "bibliography"}, s.Kind) {
			return errors.New("invalid or duplicate dossier section")
		}
		seen[s.ID] = true
		for _, e := range s.Evidence {
			if err := e.Validate(); err != nil {
				return fmt.Errorf("section %s: %w", s.ID, err)
			}
			total++
		}
	}
	if total > MaxEvidence {
		return errors.New("too many dossier evidence entries")
	}
	return nil
}

// Validate checks the evidence target and required editorial justification.
func (e Evidence) Validate() error {
	if !slices.Contains([]string{"supports", "responds", "context", "related", "counterposition", "qualification", "explanation"}, e.Relation) ||
		!Text(e.Reason, 2500, false) || !Text(e.Context, 2500, false) {
		return errors.New("evidence requires a relationship, reason and source context")
	}
	if e.External != "" {
		if !catalog.ValidID(e.External) || e.Citation != "" || e.Version != "" || e.Ordinal != nil || e.Excerpt != nil || e.ContextRange != nil {
			return errors.New("an external record is a single metadata-only target")
		}
		return nil
	}
	if !catalog.ValidID(e.Citation) || !catalog.ValidID(e.Version) || e.Ordinal == nil || *e.Ordinal < 0 || *e.Ordinal > 4096 {
		return errors.New("a local target requires exact citation, version and passage ordinal")
	}
	for _, span := range []*Range{e.Excerpt, e.ContextRange} {
		if span != nil && (span.Start < 0 || span.End <= span.Start || span.End > 1<<20) {
			return errors.New("invalid excerpt or context range")
		}
	}
	if e.ContextRange != nil && (e.Excerpt == nil || e.ContextRange.Start > e.Excerpt.Start || e.ContextRange.End < e.Excerpt.End) {
		return errors.New("an optional same-passage context range must contain the selected excerpt")
	}
	return nil
}

// Quote selects a contiguous portion of the exact original without splitting a rune or combining sequence.
func Quote(original string, span *Range) (string, error) {
	if span == nil {
		return original, nil
	}
	a, b := span.Start, span.End
	if !utf8.ValidString(original) || a < 0 || b > len(original) || b <= a || !boundary(original, a) || !boundary(original, b) {
		return "", errors.New("excerpt splits UTF-8 or a combining sequence, or lies outside the original")
	}
	return original[a:b], nil
}

func boundary(s string, i int) bool {
	if i == 0 || i == len(s) {
		return true
	}
	if i < 0 || i > len(s) || !utf8.RuneStart(s[i]) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	left, _ := utf8.DecodeLastRuneInString(s[:i])
	return !unicode.IsMark(r) && r != '\u200d' && left != '\u200d'
}

// Canonical returns the exact portable bytes and digest bound to editorial decisions.
func Canonical(d Input) ([]byte, string, error) {
	if err := d.Validate(); err != nil {
		return nil, "", err
	}
	raw, err := json.Marshal(d)
	return raw, fmt.Sprintf("%x", sha256.Sum256(raw)), err
}
