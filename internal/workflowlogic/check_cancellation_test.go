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
	cancelledFirst  = `{"sequence":1,"event":"cancellation-effective"}`
	committedFirst  = `{"sequence":1,"event":"action-committed"}`
	cancelledSecond = `{"sequence":2,"event":"cancellation-effective"}`
	committedSecond = `{"sequence":2,"event":"action-committed"}`
	committedThird  = `{"sequence":3,"event":"action-committed"}`
)

func cancellationInput(h history, events ...string) string {
	return `{"version":1,"history":"` + string(h) + `","events":[` + strings.Join(events, ",") + `]}`
}

func TestCancellationCutoff(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        outcome
		count       int
		first       uint32
	}{
		{"cutoff violated", cancellationInput(completeHistory, cancelledFirst, committedSecond), violation, 1, 2},
		{"same earlier cutoff", cancellationInput(completeHistory, cancelledFirst, cancelledSecond, committedThird), violation, 1, 3},
		{"later records preserve first conflict", cancellationInput(completeHistory, cancelledFirst, committedSecond, committedThird), violation, 2, 2},
		{"partial gap does not erase conflict", cancellationInput(partialHistory, cancelledFirst, committedThird), violation, 1, 3},
		{"only prior action", cancellationInput(completeHistory, committedFirst, cancelledSecond), satisfied, 0, 0},
		{"same order but incomplete", cancellationInput(partialHistory, committedFirst, cancelledSecond), inconclusive, 0, 0},
		{"partial cancellation without action", cancellationInput(partialHistory, cancelledFirst), inconclusive, 0, 0},
		{"partial action without cancellation", cancellationInput(partialHistory, committedSecond), inconclusive, 0, 0},
		{"complete cancellation without action", cancellationInput(completeHistory, cancelledFirst), notObserved, 0, 0},
		{"complete action without cancellation", cancellationInput(completeHistory, committedFirst), notObserved, 0, 0},
		{"empty", cancellationInput(partialHistory), notObserved, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckCancellationCutoff(t.Context(), strings.NewReader(tc.input), &out)
			var got cancellationReport
			if err != nil || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
				got.Version != schemaVersion || got.Evidence != evidenceKind || got.Rule != cancellationRule ||
				got.Outcome != tc.want || got.PostCancellationCommits != tc.count || got.FirstViolationSequence != tc.first {
				t.Fatalf("wanted %s, count %d, first %d; got %q (%v)", tc.want, tc.count, tc.first, out.String(), err)
			}
		})
	}
}

func TestCancellationCutoffRejectsInvalidTrace(t *testing.T) {
	for _, raw := range []string{
		cancellationInput(completeHistory, committedSecond),
		cancellationInput(completeHistory, cancelledFirst, committedThird),
		cancellationInput(partialHistory, committedSecond, cancelledSecond),
		cancellationInput(partialHistory, committedSecond, cancelledFirst),
		cancellationInput(partialHistory, `{"sequence":0,"event":"action-committed"}`),
		cancellationInput(completeHistory, `{"sequence":1,"event":"cancellation-requested"}`),
		cancellationInput(completeHistory, `{"sequence":1,"event":"restarted"}`),
		cancellationInput(completeHistory, `{"sequence":1,"event":"action-committed","lifecycle":"another"}`),
		cancellationInput(completeHistory, `{"sequence":1,"sequence":2,"event":"action-committed"}`),
		cancellationInput(completeHistory, `null`),
		`{"version":1,"history":"partial","events":null}`,
		strings.Repeat(" ", maxInputBytes+1),
	} {
		var out bytes.Buffer
		if err := CheckCancellationCutoff(t.Context(), strings.NewReader(raw), &out); !errors.Is(err, errCancellationTrace) || out.Len() != 0 {
			t.Fatalf("invalid input: output=%q err=%v", out.String(), err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := CheckCancellationCutoff(ctx, strings.NewReader(cancellationInput(completeHistory)), &out); !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("cancelled execution: output=%q err=%v", out.String(), err)
	}
}

func FuzzCancellationCutoff(f *testing.F) {
	f.Add(cancellationInput(completeHistory, cancelledFirst, committedSecond))
	f.Add(cancellationInput(partialHistory, committedSecond))
	f.Add(cancellationInput(completeHistory))
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := CheckCancellationCutoff(t.Context(), strings.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("rejected input wrote a report")
			}
			return
		}
		var got cancellationReport
		if json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
			got.Version != schemaVersion || got.Evidence != evidenceKind || got.Rule != cancellationRule ||
			!validHistory(got.History) || got.PostCancellationCommits > got.Commits ||
			(got.FirstViolationSequence != 0) != (got.Outcome == violation) ||
			(got.Outcome == satisfied && (got.History != completeHistory || got.Cancellations == 0 || got.Commits == 0)) {
			t.Fatalf("invalid report: %q", out.String())
		}
	})
}
