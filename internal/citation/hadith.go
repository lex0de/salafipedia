// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/citation/hadith.go

package citation

import (
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
)

// Hadith cites the exact independently attributed edition and numbering context.
func Hadith(base string, d catalog.Document, collection string, numbers []hadith.Number, sections string) string {
	fields := []string{Reference(base, d), "collection: " + collection, "upstream revision: " + d.UpstreamVersion}
	if sections != "" {
		fields = append(fields, sections)
	}
	for _, n := range numbers {
		fields = append(fields, n.Scheme+": "+n.Value)
	}
	if catalog.SafeURL(d.SourceURL) {
		fields = append(fields, "original source: "+d.SourceURL)
	}
	return strings.Join(fields, ". ")
}

// Grade identifies the actual assertion source without inventing publication details.
// Callers must check export permission before including the original assessment.
func Grade(c hadith.Component, permalink string) string {
	fields := []string{c.Scholar, c.Work, c.Reference, "source: " + c.SourceID, "assertion revision: " + c.Revision, "verification: " + c.Verification}
	if c.GradingEdition != "" {
		fields = append(fields, "grading edition: "+c.GradingEdition)
	}
	if c.Qualification != "" {
		fields = append(fields, c.Qualification)
	}
	fields = append(fields, permalink)
	return strings.Join(fields, ". ")
}
