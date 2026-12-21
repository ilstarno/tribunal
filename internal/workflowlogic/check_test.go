// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"strings"
	"testing"
)

const (
	tracePrefix    = `{"version":1,"history":"`
	rulesPrefix    = `","rules":[{"id":"dispatch-prerequisites","target":"dispatch","requires":["paid","reserved"]}],"events":[`
	validPrefix    = tracePrefix + string(completeHistory) + rulesPrefix
	endInput       = `]}`
	paidEvent      = `{"sequence":1,"event":"paid"}`
	reservedEvent  = `{"sequence":2,"event":"reserved"}`
	dispatchEvent  = `{"sequence":3,"event":"dispatch"}`
	latePayment    = `{"sequence":4,"event":"paid"}`
	secondDispatch = `{"sequence":5,"event":"dispatch"}`
	earlyMissing   = `{"sequence":1,"event":"opened"},` + reservedEvent + `,` + dispatchEvent
)

func TestCheckEvaluatesOrderedObservations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  history
		input string
		want  ruleResult
	}{
		{"prerequisites observed", completeHistory, paidEvent + `,` + reservedEvent + `,` + dispatchEvent, ruleResult{Outcome: satisfied, Satisfied: 1}},
		{"late payment does not cure earlier dispatch", completeHistory, earlyMissing + `,` + latePayment + `,` + secondDispatch, ruleResult{Outcome: violation, Satisfied: 1, Violations: 1, FirstViolation: 3}},
		{"partial missing payment", partialHistory, reservedEvent + `,` + dispatchEvent, ruleResult{Outcome: inconclusive, Inconclusive: 1, FirstInconclusive: 3}},
		{"partial observations can establish event order", partialHistory, paidEvent + `,` + reservedEvent + `,` + dispatchEvent, ruleResult{Outcome: satisfied, Satisfied: 1}},
		{"nothing dispatched", completeHistory, paidEvent, ruleResult{Outcome: notObserved}},
		{"valid empty trace", completeHistory, "", ruleResult{Outcome: notObserved}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			input := tracePrefix + string(tc.mode) + rulesPrefix + tc.input + endInput
			if err := Check(t.Context(), strings.NewReader(input), &out); err != nil {
				t.Fatal(err)
			}
			var got report
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil {
				t.Fatal(err)
			}
			tc.want.ID = "dispatch-prerequisites"
			if got.Outcome != tc.want.Outcome || got.Evidence != evidenceKind || len(got.Rules) != 1 || got.Rules[0] != tc.want {
				t.Fatalf("unexpected report: %s", out.Bytes())
			}
		})
	}
}

func TestCheckRejectsUntrustedInputWithoutOutput(t *testing.T) {
	base := validPrefix + paidEvent + endInput
	for name, input := range map[string]string{
		"unknown field":           strings.Replace(base, `"version":1`, `"version":1,"checksum":"ignore"`, 1),
		"duplicate member":        strings.Replace(base, `"version":1`, `"version":1,"version":1`, 1),
		"unknown version":         strings.Replace(base, `"version":1`, `"version":2`, 1),
		"wrong-case member":       strings.Replace(base, `"events"`, `"Events"`, 1),
		"duplicate prerequisites": strings.Replace(base, `"paid","reserved"`, `"paid","paid"`, 1),
		"empty prerequisites":     strings.Replace(base, `"paid","reserved"`, ``, 1),
		"self prerequisite":       strings.Replace(base, `"paid","reserved"`, `"dispatch"`, 1),
		"duplicate rule ID":       strings.Replace(base, `}],"events"`, `},{"id":"dispatch-prerequisites","target":"x","requires":["y"]}],"events"`, 1),
		"insecure identifier":     strings.Replace(base, `"paid"`, `"paid\u202e"`, 1),
		"missing history":         strings.Replace(base, `"history":"complete-from-start",`, ``, 1),
		"null array":              strings.Replace(base, "["+paidEvent+"]", "null", 1),
		"gap in complete trace":   validPrefix + reservedEvent + endInput,
		"out of order":            tracePrefix + string(partialHistory) + rulesPrefix + reservedEvent + `,` + paidEvent + endInput,
		"duplicate sequence":      tracePrefix + string(partialHistory) + rulesPrefix + paidEvent + `,` + paidEvent + endInput,
		"trailing payload":        base + `{}`,
		"byte bound":              base + strings.Repeat(" ", maxInputBytes),
		"depth bound":             strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1),
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Check(t.Context(), strings.NewReader(input), &out); err != errTrace || out.Len() != 0 {
				t.Fatalf("err=%v out=%q", err, out.Bytes())
			}
		})
	}
}

func TestCheckCancellationLeavesOutputEmpty(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := Check(ctx, strings.NewReader(validPrefix+endInput), &out); err != context.Canceled || out.Len() != 0 {
		t.Fatalf("err=%v out=%q", err, out.Bytes())
	}
}

func FuzzCheck(f *testing.F) {
	f.Add([]byte(validPrefix + paidEvent + `,` + reservedEvent + `,` + dispatchEvent + endInput))
	f.Add([]byte(tracePrefix + string(partialHistory) + rulesPrefix + endInput))
	f.Add([]byte(`{"version":null}`))
	f.Fuzz(func(t *testing.T, input []byte) {
		var out bytes.Buffer
		err := Check(t.Context(), bytes.NewReader(input), &out)
		if err != nil && out.Len() != 0 {
			t.Fatalf("rejection emitted report: %q", out.Bytes())
		}
		if err == nil {
			var result report
			if err := json.Unmarshal(out.Bytes(), &result, json.RejectUnknownMembers(true)); err != nil || result.Evidence != evidenceKind {
				t.Fatalf("invalid report: %s", out.Bytes())
			}
		}
	})
}
