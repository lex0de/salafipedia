// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/writing/model.go

// Package writing models independently sourced contemporary writing records.
package writing

// Credit identifies a registry agent and the role supplied by the edition.
type Credit struct {
	Agent string `json:"agent"`
	Role  string `json:"role"`
}

// Topic separates reviewed editorial labels from original source categories.
type Topic struct {
	ID     string `json:"id"`
	Origin string `json:"origin"`
	Label  string `json:"label,omitempty"`
}

// Transcript describes an existing textual lesson and its source locators.
type Transcript struct {
	Series    string `json:"series,omitempty"`
	Session   string `json:"session,omitempty"`
	Media     string `json:"media_url,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Revision  string `json:"revision"`
	Status    string `json:"status"`
}

// Metadata preserves source-supplied attribution and original date labels.
type Metadata struct {
	Type       string      `json:"type"`
	Credits    []Credit    `json:"credits"`
	Topics     []Topic     `json:"topics,omitempty"`
	Number     string      `json:"number,omitempty"`
	Gregorian  string      `json:"gregorian,omitempty"`
	Hijri      string      `json:"hijri,omitempty"`
	DateLabel  string      `json:"date_label,omitempty"`
	Transcript *Transcript `json:"transcript,omitempty"`
}
