// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/book.go

package citation

import (
	"slices"
	"strings"

	"github.com/lex0de/salafipedia/internal/store"
)

// Book formats a version-pinned citation using the edition's attributed metadata.
func Book(base string, r store.BookReading) string {
	publisher := ""
	if r.Source.Publisher != nil {
		publisher = *r.Source.Publisher
	}
	pieces := []string{store.BookContributors(r), r.Work, r.Edition, "Editor " + r.Source.Book.Editor, "Translator " + strings.Join(r.Source.Translators, ", "), publisher, r.Source.Book.Publication, r.Locator, r.Source.Book.CorpusURI, r.Revision, r.Source.Provider, r.URL, base + r.Path()}
	return strings.Join(slices.DeleteFunc(pieces, func(v string) bool { return strings.TrimSpace(v) == "" || v == "Editor " || v == "Translator " }), " · ")
}
