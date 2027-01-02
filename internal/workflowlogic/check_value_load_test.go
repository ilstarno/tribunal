// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"strings"
	"testing"
)

func TestValueComparisonObservations(t *testing.T) {
	const prefix = `{"version":1,"history":"complete-from-start","observations":`
	const suffix = `}`
	cases := []struct {
		name  string
		input string
		want  outcome
	}{
		{"equal", prefix + `[{"sequence":1,"reference_value":-3,"applied_value":-3}]` + suffix, satisfied},
		{"different", prefix + `[{"sequence":1,"reference_value":0,"applied_value":1}]` + suffix, violation},
		{"missing reference", prefix + `[{"sequence":1,"applied_value":1}]` + suffix, inconclusive},
		{"missing applied", prefix + `[{"sequence":1,"reference_value":1}]` + suffix, inconclusive},
		{"empty", prefix + `[]` + suffix, notObserved},
		{"overflow", prefix + `[{"sequence":1,"reference_value":9223372036854775808,"applied_value":1}]` + suffix, rejectedObservation},
		{"noninteger", prefix + `[{"sequence":1,"reference_value":1.5,"applied_value":1}]` + suffix, rejectedObservation},
		{"gap", prefix + `[{"sequence":2,"reference_value":7,"applied_value":7}]` + suffix, rejectedObservation},
		{"partial match", strings.Replace(prefix+`[{"sequence":4,"reference_value":7,"applied_value":7}]`+suffix, string(completeHistory), string(partialHistory), 1), inconclusive},
		{"partial mismatch", strings.Replace(prefix+`[{"sequence":4,"reference_value":7,"applied_value":8}]`+suffix, string(completeHistory), string(partialHistory), 1), violation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertObservation(t, inspectValueComparison, tc.input, tc.want)
		})
	}
}

func TestLoadLimitObservations(t *testing.T) {
	const prefix = `{"version":1,"history":"complete-from-start","max_queue_depth":8,"max_wait_millis":100,"observations":`
	const suffix = `}`
	cases := []struct {
		name  string
		input string
		want  outcome
	}{
		{"both boundary", prefix + `[{"sequence":1,"queue_depth":8,"wait_millis":100}]` + suffix, satisfied},
		{"queue overflow", prefix + `[{"sequence":1,"queue_depth":9,"wait_millis":100}]` + suffix, violation},
		{"wait overflow unknown queue", prefix + `[{"sequence":1,"wait_millis":101}]` + suffix, violation},
		{"missing wait", prefix + `[{"sequence":1,"queue_depth":2}]` + suffix, inconclusive},
		{"missing queue", prefix + `[{"sequence":1,"wait_millis":2}]` + suffix, inconclusive},
		{"empty", prefix + `[]` + suffix, notObserved},
		{"negative measurement", prefix + `[{"sequence":1,"queue_depth":-1,"wait_millis":0}]` + suffix, rejectedObservation},
		{"missing limit", `{"version":1,"history":"partial","max_queue_depth":8,"observations":[]}`, rejectedObservation},
		{"duplicate", prefix + `[{"sequence":1,"queue_depth":8,"wait_millis":100},{"sequence":1,"queue_depth":8,"wait_millis":100}]` + suffix, rejectedObservation},
		{"partial violation", strings.Replace(prefix+`[{"sequence":3,"queue_depth":9,"wait_millis":100}]`+suffix, string(completeHistory), string(partialHistory), 1), violation},
		{"partial match", strings.Replace(prefix+`[{"sequence":3,"queue_depth":7,"wait_millis":100}]`+suffix, string(completeHistory), string(partialHistory), 1), inconclusive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertObservation(t, inspectLoadLimits, tc.input, tc.want)
		})
	}
}
