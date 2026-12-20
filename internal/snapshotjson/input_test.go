// Project: Tribunal contributors
// Author: Indrit Zeqiri

package snapshotjson

import (
	"encoding/json/jsontext"
	"testing"
)

func TestObjectRejectsAliasesOfCanonicalSnakeCaseFields(t *testing.T) {
	const field = "impact_statement"
	cases := []struct {
		raw      string
		accepted bool
	}{
		{`{"impact_statement":"x","unrelated":"y"}`, true},
		{`{"impact_statement":"x","ImpactStatement":"y"}`, false},
		{`{"IMPACT_STATEMENT":"y"}`, false},
		{`{"impact-statement":"y"}`, false},
		{`{"impact_statement":"x","impact_statement":"y"}`, false},
	}
	for _, tc := range cases {
		if _, ok := Object(jsontext.Value(tc.raw), field); ok != tc.accepted {
			t.Fatalf("accepted %q = %v", tc.raw, ok)
		}
	}
}
