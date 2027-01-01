// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"io"
	"strings"
	"testing"
)

const rejectedObservation outcome = ""

func TestBusinessValueObservations(t *testing.T) {
	const prefix = `{"version":1,"history":"complete-from-start","minimum":-10,"maximum":10,"observations":`
	const suffix = `}`
	cases := []struct {
		name  string
		input string
		want  outcome
	}{
		{"lower boundary", prefix + `[{"sequence":1,"value":-10}]` + suffix, satisfied},
		{"upper boundary", prefix + `[{"sequence":1,"value":10}]` + suffix, satisfied},
		{"below minimum", prefix + `[{"sequence":1,"value":-11}]` + suffix, violation},
		{"above maximum", prefix + `[{"sequence":1,"value":11}]` + suffix, violation},
		{"unknown", prefix + `[{"sequence":1,"value":null}]` + suffix, inconclusive},
		{"absent", prefix + `[]` + suffix, notObserved},
		{"gap", prefix + `[{"sequence":2,"value":3}]` + suffix, rejectedObservation},
		{"duplicate", prefix + `[{"sequence":1,"value":3},{"sequence":1,"value":3}]` + suffix, rejectedObservation},
		{"fraction", prefix + `[{"sequence":1,"value":1.2}]` + suffix, rejectedObservation},
		{"overflow", prefix + `[{"sequence":1,"value":9223372036854775808}]` + suffix, rejectedObservation},
		{"unknown field", prefix + `[{"sequence":1,"value":1,"passed":true}]` + suffix, rejectedObservation},
		{"partial contradiction", `{"version":1,"history":"partial","minimum":-10,"maximum":10,"observations":[{"sequence":7,"value":11}]}`, violation},
		{"partial match", `{"version":1,"history":"partial","minimum":-10,"maximum":10,"observations":[{"sequence":7,"value":0}]}`, inconclusive},
		{"inverted bounds", `{"version":1,"history":"complete-from-start","minimum":10,"maximum":-10,"observations":[]}`, rejectedObservation},
		{"missing bound", `{"version":1,"history":"complete-from-start","minimum":0,"observations":[]}`, rejectedObservation},
		{"extreme bounds", `{"version":1,"history":"complete-from-start","minimum":-9223372036854775808,"maximum":9223372036854775807,"observations":[{"sequence":1,"value":-9223372036854775808},{"sequence":2,"value":9223372036854775807}]}`, satisfied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertObservation(t, inspectBusinessValues, tc.input, tc.want)
		})
	}
}

func TestDecisionEvidenceObservations(t *testing.T) {
	const prefix = `{"version":1,"history":"complete-from-start","observations":`
	const suffix = `}`
	const full = `[{"sequence":1,"correlation_recorded":true,"policy_recorded":true,"actor_class_recorded":true,"outcome_recorded":true,"state_change_recorded":true}]`
	cases := []struct {
		name  string
		input string
		want  outcome
	}{
		{"all recorded", prefix + full + suffix, satisfied},
		{"missing record", prefix + `[{"sequence":1,"policy_recorded":false}]` + suffix, violation},
		{"unknown record", prefix + `[{"sequence":1,"policy_recorded":null}]` + suffix, inconclusive},
		{"absent observations", prefix + `[]` + suffix, notObserved},
		{"gap", prefix + `[{"sequence":3}]` + suffix, rejectedObservation},
		{"wrong type", prefix + `[{"sequence":1,"policy_recorded":"true"}]` + suffix, rejectedObservation},
		{"duplicate field", prefix + `[{"sequence":1,"policy_recorded":false,"policy_recorded":true}]` + suffix, rejectedObservation},
		{"unknown field", prefix + `[{"sequence":1,"verified":true}]` + suffix, rejectedObservation},
		{"partial failure", `{"version":1,"history":"partial","observations":[{"sequence":7,"correlation_recorded":false}]}`, violation},
		{"partial match", strings.Replace(prefix+full+suffix, string(completeHistory), string(partialHistory), 1), inconclusive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertObservation(t, inspectDecisionEvidence, tc.input, tc.want)
		})
	}
}

func assertObservation(t *testing.T, inspect func(context.Context, io.Reader) (FamilyObservation, error), input string, want outcome) {
	t.Helper()
	result, err := inspect(t.Context(), strings.NewReader(input))
	if want == rejectedObservation {
		if err == nil {
			t.Fatal("accepted invalid trace")
		}
		return
	}
	if err != nil || result.Outcome != want {
		t.Fatalf("wanted %s, got %+v (%v)", want, result, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := inspect(ctx, strings.NewReader(input)); err == nil {
		t.Fatal("accepted cancelled review")
	}
}
