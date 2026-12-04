// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/books/model.go

// Package books defines the provenance of structured book passages.
package books

// Header holds source volume identities and the original OpenITI header.
type Header struct {
	Volumes        []string `json:"volumes"`
	OriginalHeader string   `json:"original_header,omitempty"`
}

// Location distinguishes edition-supplied print pagination from digital markers.
type Location struct {
	Semantic   *SemanticLocator `json:"semantic,omitempty"`
	Volume     string           `json:"volume"`
	Page       string           `json:"page,omitempty"`
	Basis      string           `json:"basis"`
	FirstLine  int              `json:"first_line,omitempty"`
	LastLine   int              `json:"last_line,omitempty"`
	References []Reference      `json:"references,omitempty"`
}

// Reference retains its source wording as a permission-checked passage ordinal.
type Reference struct {
	Ordinal       int    `json:"ordinal"`
	TargetOrdinal *int   `json:"target_ordinal,omitempty"`
	Kind          string `json:"kind"`
	State         string `json:"state"`
	Target        string `json:"target,omitempty"`
	Evidence      string `json:"evidence,omitempty"`
}
