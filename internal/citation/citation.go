// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/citation.go

// Package citation formats metadata-only references to immutable reader versions.
package citation

import (
	"net/url"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
)

// Reference omits missing fields rather than inventing page or volume numbers.
// No body quotation is exported, independently of display permission.
func Reference(baseURL string, d catalog.Document) string {
	fields := []string{}
	for _, v := range []string{d.Author, d.Work, d.Edition, d.EditionStatement} {
		if v != "" {
			fields = append(fields, v)
		}
	}
	if d.Translator != "" {
		fields = append(fields, "translator: "+d.Translator)
	}
	fields = append(fields, "source: "+d.SourceID, "locator: "+d.Locator, "document: "+d.ID, "version: "+d.Version)
	if d.UpstreamVersion != "" {
		fields = append(fields, "revision: "+d.UpstreamVersion)
	}
	if catalog.SafeURL(d.SourceURL) {
		fields = append(fields, "original: "+d.SourceURL)
	}
	fields = append(fields, strings.TrimSuffix(baseURL, "/")+"/documents/"+url.PathEscape(d.ID)+"/versions/"+url.PathEscape(d.Version))
	return strings.Join(fields, ". ")
}
