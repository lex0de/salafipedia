// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/rights/rights.go

// Package rights defines independent, fail-closed content capabilities.
package rights

import "fmt"

// Permissions concerns bodies, never permission correspondence or credentials.
type Permissions map[string]string

// Capabilities is the version-one registry vocabulary.
var Capabilities = [...]string{"fetch", "store", "index", "display", "export", "redistribute"}

// Validate rejects missing decisions, extra operations and unknown vocabulary.
func (p Permissions) Validate() error {
	if len(p) != len(Capabilities) {
		return fmt.Errorf("six explicit permission decisions required")
	}
	for _, key := range Capabilities {
		switch p[key] {
		case "allow", "deny", "unknown":
		default:
			return fmt.Errorf("invalid %s permission", key)
		}
	}
	return nil
}

// Allows requires affirmative decisions for every requested capability.
func (p Permissions) Allows(capabilities ...string) bool {
	for _, capability := range capabilities {
		if p[capability] != "allow" {
			return false
		}
	}
	return len(capabilities) > 0
}
