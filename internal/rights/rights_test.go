// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/rights/rights_test.go

package rights

import "testing"

func TestFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name         string
		p            Permissions
		capabilities []string
		want         bool
	}{
		{"absent", nil, []string{"display"}, false}, {"unknown", Permissions{"display": "unknown"}, []string{"display"}, false}, {"deny", Permissions{"display": "deny"}, []string{"display"}, false}, {"display alone", Permissions{"display": "allow"}, []string{"display", "index"}, false}, {"allowed", Permissions{"store": "allow", "display": "allow"}, []string{"store", "display"}, true}, {"empty request", Permissions{"display": "allow"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.p.Allows(tc.capabilities...) != tc.want {
				t.Fatal("wrong decision")
			}
		})
	}
}
