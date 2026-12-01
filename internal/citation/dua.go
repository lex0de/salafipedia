// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/dua.go

package citation

import (
	"slices"
	"strings"

	"github.com/lex0de/salafipedia/internal/store"
)

// Dua formats an exact edition citation using only exportable reference passages.
func Dua(base, collection string, record store.DuaReading) string {
	var refs []string
	for _, p := range record.Texts {
		if p.Role == "reference" && p.CanExport {
			refs = append(refs, p.Text)
		}
	}
	fields := []string{collection, record.Author, record.Title, strings.TrimSpace(record.ArabicChapter + " " + record.EnglishChapter), record.Locator, record.Contributor, record.Provider, record.Source, record.Revision, strings.Join(refs, "; "), record.URL, base + record.Path()}
	return strings.Join(slices.DeleteFunc(fields, func(s string) bool { return s == "" }), " · ")
}
