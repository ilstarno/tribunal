// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

const (
	failedAtOne   = `{"sequence":1,"event":"failed"}`
	failedAtTwo   = `{"sequence":2,"event":"failed"}`
	restoredAtTwo = `{"sequence":2,"event":"consistency-restored"}`
	assignedAtOne = `{"sequence":1,"event":"reconciliation-handoff-accepted"}`
	assignedAtTwo = `{"sequence":2,"event":"reconciliation-handoff-accepted"}`
	closedAtTwo   = `{"sequence":2,"event":"closed"}`
	closedAtThree = `{"sequence":3,"event":"closed"}`
)

func recoveryInput(h history, events ...string) string {
	return `{"version":1,"history":"` + string(h) + `","events":[` + strings.Join(events, ",") + `]}`
}

func TestFailureRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, input       string
		want              outcome
		restored, handoff uint32
	}{
		{"restoration", recoveryInput(completeHistory, failedAtOne, restoredAtTwo, closedAtThree), satisfied, 2, 0},
		{"accepted handoff", recoveryInput(completeHistory, failedAtOne, assignedAtTwo, closedAtThree), satisfied, 0, 2},
		{"close without recovery", recoveryInput(completeHistory, failedAtOne, closedAtTwo), violation, 0, 0},
		{"handoff before failure", recoveryInput(completeHistory, assignedAtOne, failedAtTwo, closedAtThree), violation, 0, 0},
		{"partial missing record", recoveryInput(partialHistory, failedAtOne, closedAtThree), inconclusive, 0, 0},
		{"partial apparent recovery", recoveryInput(partialHistory, failedAtOne, restoredAtTwo, closedAtThree), inconclusive, 2, 0},
		{"not closed yet", recoveryInput(completeHistory, failedAtOne, restoredAtTwo), notObserved, 2, 0},
		{"no observed failure", recoveryInput(completeHistory, assignedAtOne, closedAtTwo), notObserved, 0, 0},
		{"empty", recoveryInput(partialHistory), notObserved, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckFailureRecovery(t.Context(), strings.NewReader(tc.input), &out)
			var got recoveryReport
			if err != nil || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
				got.Version != schemaVersion || got.Evidence != evidenceKind || got.Rule != recoveryRule ||
				got.Outcome != tc.want || got.FirstRestoredSequence != tc.restored || got.FirstHandoffSequence != tc.handoff {
				t.Fatalf("want %s, restored %d, handoff %d; got %q (%v)", tc.want, tc.restored, tc.handoff, out.String(), err)
			}
		})
	}
}

func TestFailureRecoveryRejectsInvalidTrace(t *testing.T) {
	for _, raw := range []string{
		recoveryInput(completeHistory, failedAtOne, failedAtTwo, closedAtThree),
		recoveryInput(completeHistory, failedAtOne, closedAtTwo, `{"sequence":3,"event":"consistency-restored"}`),
		recoveryInput(partialHistory, failedAtOne, closedAtTwo, closedAtThree),
		recoveryInput(partialHistory, closedAtTwo, failedAtOne),
		recoveryInput(completeHistory, failedAtOne, closedAtThree),
		recoveryInput(partialHistory, failedAtOne, restoredAtTwo, closedAtTwo),
		recoveryInput(completeHistory, failedAtOne, `{"sequence":2,"event":"reconciliation-requested"}`, closedAtThree),
		recoveryInput(completeHistory, `{"sequence":1,"event":"failed","operation_id":"unrelated"}`),
		recoveryInput(completeHistory, `{"sequence":1,"event":"failed","event":"closed"}`),
		recoveryInput(completeHistory, `null`),
		`{"version":1,"history":"partial","events":null}`,
		strings.Repeat(" ", maxInputBytes+1),
	} {
		var out bytes.Buffer
		if err := CheckFailureRecovery(t.Context(), strings.NewReader(raw), &out); !errors.Is(err, errRecoveryTrace) || out.Len() != 0 {
			t.Fatalf("invalid recovery trace: output=%q error=%v", out.String(), err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := CheckFailureRecovery(ctx, strings.NewReader(recoveryInput(completeHistory)), &out); !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("cancelled execution: output=%q err=%v", out.String(), err)
	}
}

func FuzzFailureRecovery(f *testing.F) {
	f.Add(recoveryInput(completeHistory, failedAtOne, closedAtTwo))
	f.Add(recoveryInput(completeHistory, failedAtOne, restoredAtTwo, closedAtThree))
	f.Add(recoveryInput(partialHistory, failedAtOne, assignedAtTwo, closedAtThree))
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := CheckFailureRecovery(t.Context(), strings.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid trace produced output")
			}
			return
		}
		var got recoveryReport
		if json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
			got.Version != schemaVersion || got.Evidence != evidenceKind || got.Rule != recoveryRule || !validHistory(got.History) {
			t.Fatalf("unexpected report %q", out.String())
		}
		switch got.Outcome {
		case satisfied, violation:
			if got.History != completeHistory || got.FailureSequence == 0 || got.ClosureSequence <= got.FailureSequence ||
				(got.Outcome == satisfied) != (got.FirstHandoffSequence != 0 || got.FirstRestoredSequence != 0) {
				t.Fatalf("conflicting outcome: %q", out.String())
			}
		case inconclusive, notObserved:
		default:
			t.Fatalf("unexpected outcome %q", got.Outcome)
		}
	})
}
