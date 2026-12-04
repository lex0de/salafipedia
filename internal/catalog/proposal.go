// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/proposal.go

package catalog

import (
	"encoding/json"
	"fmt"
	"time"
)

// Propose appends an edition to a new registry snapshot and validates the complete result.
func (r *Registry) Propose(source Source, reviewed time.Time) ([]byte, error) {
	if source.Enabled || source.Verification.Body || source.Verification.Owner || source.Verification.Reviewer != nil {
		return nil, fmt.Errorf("a proposal cannot record editorial approval or enable a body")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(r.raw, &fields); err != nil {
		return nil, err
	}
	var previous []json.RawMessage
	if err := json.Unmarshal(fields["sources"], &previous); err != nil {
		return nil, err
	}
	additional, err := json.Marshal(source)
	if err != nil {
		return nil, err
	}
	fields["sources"], err = json.Marshal(append(previous, additional))
	if err != nil {
		return nil, err
	}
	fields["registry_revision"] = fmt.Appendf(nil, "%d", r.Revision+1)
	fields["reviewed_at"], err = json.Marshal(reviewed.UTC().Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	result, err := json.MarshalIndent(fields, "", "\t")
	if err != nil {
		return nil, err
	}
	result = append(result, '\n')
	if _, err := Parse(result); err != nil {
		return nil, err
	}
	return result, nil
}
