// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/dua/detail.go

// Package dua models evidence attached to independently sourced supplication passages.
package dua

import (
	"errors"

	"github.com/lex0de/salafipedia/internal/catalog"
)

// Detail belongs to one permission-checked passage. Text always retains the original wording.
type Detail struct {
	Topic     string `json:"topic,omitempty"`
	Origin    string `json:"origin,omitempty"`
	Context   string `json:"context,omitempty"`
	Reference string `json:"reference,omitempty"`
	CountKind string `json:"count_kind,omitempty"`
	Minimum   *int   `json:"minimum,omitempty"`
	Maximum   *int   `json:"maximum,omitempty"`
	State     string `json:"state,omitempty"`
	Locator   string `json:"locator,omitempty"`
	Target    string `json:"target,omitempty"`
}

// Validate enforces distinct evidence shapes without supplying missing counts.
func (d Detail) Validate(role string) error {
	invalid := errors.New("invalid dua passage evidence")
	switch role {
	case "context":
		if !catalog.ValidID(d.Topic) || (d.Origin != "source" && d.Origin != "editorial") || d.Reference == "" {
			return invalid
		}
		d.Topic, d.Origin, d.Reference = "", "", ""
	case "repetition":
		if !catalog.ValidID(d.Topic) || d.Context == "" || d.Reference == "" {
			return invalid
		}
		switch d.CountKind {
		case "exact":
			if d.Minimum == nil || *d.Minimum < 1 || d.Maximum != nil {
				return invalid
			}
		case "range":
			if d.Minimum == nil || d.Maximum == nil || *d.Minimum < 1 || *d.Maximum <= *d.Minimum {
				return invalid
			}
		case "conditional":
			if d.Minimum != nil || d.Maximum != nil {
				return invalid
			}
		default:
			return invalid
		}
		d.Topic, d.Context, d.Reference, d.CountKind = "", "", "", ""
		d.Minimum, d.Maximum = nil, nil
	case "reference":
		switch d.State {
		case "verified-local":
			if !catalog.ValidID(d.Target) || d.Reference == "" || d.Locator == "" {
				return invalid
			}
		case "verified-external":
			if !catalog.SafeURL(d.Target) || d.Reference == "" {
				return invalid
			}
		case "ambiguous", "unresolved", "not-admitted":
			if d.Target != "" {
				return invalid
			}
		default:
			return invalid
		}
		d.State, d.Target, d.Reference, d.Locator = "", "", "", ""
	}
	if d != (Detail{}) {
		return invalid
	}
	return nil
}
