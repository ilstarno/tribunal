// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"encoding/json/v2"
	"strings"
	"testing"
)

const (
	policyID           = "order-dispatch"
	policyRevision     = 7
	nextPolicyRevision = 8
	policyPrefix       = `{"version":1,"policy":{"id":"order-dispatch","revision":7,"rules":[{"id":"dispatch-prerequisites","target":"dispatch","requires":["paid","reserved"]}]},"trace":{"history":"`
	policyEventList    = `","events":[`
	policySuffix       = `]}}`
)

func TestPolicyEvaluationMatchesInlineRules(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mode   history
		events string
		want   outcome
	}{
		{"late payment", completeHistory, earlyMissing + "," + latePayment, violation},
		{"correct order", completeHistory, paidEvent + "," + reservedEvent + "," + dispatchEvent, satisfied},
		{"incomplete evidence", partialHistory, reservedEvent + "," + dispatchEvent, inconclusive},
		{"no relevant observation", completeHistory, paidEvent, notObserved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := PolicySelection{ID: policyID, Revision: policyRevision}
			input := policyPrefix + string(tc.mode) + policyEventList + tc.events + policySuffix
			var out, legacy bytes.Buffer
			if err := CheckPolicy(t.Context(), selected, strings.NewReader(input), &out); err != nil {
				t.Fatal(err)
			}
			legacyInput := tracePrefix + string(tc.mode) + rulesPrefix + tc.events + endInput
			if err := Check(t.Context(), strings.NewReader(legacyInput), &legacy); err != nil {
				t.Fatal(err)
			}
			var got policyReport
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil {
				t.Fatal(err)
			}
			assessment, err := json.Marshal(got.Assessment)
			if err != nil || got.Policy != selected || got.Version != schemaVersion ||
				got.Assessment.Outcome != tc.want || !bytes.Equal(assessment, legacy.Bytes()) {
				t.Fatalf("unexpected selected report: %s", out.Bytes())
			}
		})
	}
}

func TestPolicyRevisionChangesEvaluationOfSameTrace(t *testing.T) {
	input := policyPrefix + string(completeHistory) + policyEventList + earlyMissing + policySuffix
	updated := strings.Replace(strings.Replace(input, `"revision":7`, `"revision":8`, 1), `"paid","reserved"`, `"reserved"`, 1)
	var out bytes.Buffer
	selected := PolicySelection{ID: policyID, Revision: nextPolicyRevision}
	if err := CheckPolicy(t.Context(), selected, strings.NewReader(updated), &out); err != nil {
		t.Fatal(err)
	}
	var got policyReport
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Assessment.Outcome != satisfied || got.Policy != selected {
		t.Fatalf("unexpected evaluation: %s", out.Bytes())
	}
}

func TestPolicyInputRejectedWithoutReport(t *testing.T) {
	base := policyPrefix + string(completeHistory) + policyEventList + paidEvent + policySuffix
	selected := PolicySelection{ID: policyID, Revision: policyRevision}
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"id mismatch", strings.Replace(base, policyID, "another-policy", 1), errPolicySelection},
		{"revision mismatch", strings.Replace(base, `"revision":7`, `"revision":8`, 1), errPolicySelection},
		{"zero revision", strings.Replace(base, `"revision":7`, `"revision":0`, 1), errPolicyRequest},
		{"overflow revision", strings.Replace(base, `"revision":7`, `"revision":4294967296`, 1), errPolicyRequest},
		{"missing revision", strings.Replace(base, `"revision":7,`, "", 1), errPolicyRequest},
		{"revision string", strings.Replace(base, `"revision":7`, `"revision":"7"`, 1), errPolicyRequest},
		{"duplicate revision", strings.Replace(base, `"revision":7`, `"revision":7,"revision":7`, 1), errPolicyRequest},
		{"unknown version", strings.Replace(base, `"version":1`, `"version":2`, 1), errPolicyRequest},
		{"duplicate version", strings.Replace(base, `"version":1`, `"version":1,"version":1`, 1), errPolicyRequest},
		{"null policy", `{"version":1,"policy":null,"trace":{"history":"partial","events":[]}}`, errPolicyRequest},
		{"null trace", strings.Split(base, `"trace":`)[0] + `"trace":null}`, errPolicyRequest},
		{"null events", strings.Replace(base, "["+paidEvent+"]", "null", 1), errPolicyRequest},
		{"rules supplied by trace", strings.Replace(base, `"trace":{"history"`, `"trace":{"rules":[],"history"`, 1), errPolicyRequest},
		{"duplicate history", strings.Replace(base, `"trace":{"history"`, `"trace":{"history":"partial","history"`, 1), errPolicyRequest},
		{"policy includes observations", strings.Replace(base, `"policy":{"id"`, `"policy":{"events":[],"id"`, 1), errPolicyRequest},
		{"complete trace gap", strings.Replace(base, paidEvent, reservedEvent, 1), errPolicyRequest},
		{"trailing document", base + "{}", errPolicyRequest},
		{"byte limit", base + strings.Repeat(" ", maxInputBytes), errPolicyRequest},
		{"depth limit", strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1), errPolicyRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := CheckPolicy(t.Context(), selected, strings.NewReader(tc.input), &out); err != tc.want || out.Len() != 0 {
				t.Fatalf("err=%v out=%q", err, out.Bytes())
			}
		})
	}
}

func FuzzCheckPolicy(f *testing.F) {
	f.Add([]byte(policyPrefix + string(completeHistory) + policyEventList + earlyMissing + policySuffix))
	f.Add([]byte(`{"version":1,"trace":{"rules":[]}}`))
	f.Fuzz(func(t *testing.T, input []byte) {
		selected := PolicySelection{ID: policyID, Revision: policyRevision}
		var out bytes.Buffer
		err := CheckPolicy(t.Context(), selected, bytes.NewReader(input), &out)
		if err != nil && out.Len() != 0 {
			t.Fatal("rejection emitted report")
		}
		if err == nil {
			var got policyReport
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
				got.Version != schemaVersion || got.Policy != selected || got.Assessment.Evidence != evidenceKind {
				t.Fatalf("unexpected evaluation: %s", out.Bytes())
			}
		}
	})
}
