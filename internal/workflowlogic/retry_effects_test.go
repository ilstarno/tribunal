// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"testing"
)

const (
	receiptA       = "reservation-a"
	receiptB       = "reservation-b"
	receiptC       = "reservation-c"
	retryPrefix    = `{"version":1,"history":"partial","committed_receipts":`
	retriedEffects = `["reservation-a","reservation-a","reservation-b"]`
)

func TestRetryEffectsDecisions(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		history                  history
		receipts                 []string
		want                     outcome
		distinct, repeats, first int
	}{
		{"duplicate delivery is one effect", completeHistory, []string{receiptA, receiptA}, satisfied, 1, 1, 0},
		{"partial cannot clear", partialHistory, []string{receiptA, receiptA}, inconclusive, 1, 1, 0},
		{"second effect after repeat", partialHistory, []string{receiptA, receiptA, receiptB, receiptA, receiptC}, violation, 3, 2, 3},
		{"complete second effect", completeHistory, []string{receiptA, receiptB}, violation, 2, 0, 2},
		{"labels use exact identity", completeHistory, []string{receiptA, strings.ToUpper(receiptA)}, violation, 2, 0, 2},
		{"complete empty is not success", completeHistory, []string{}, notObserved, 0, 0, 0},
		{"partial empty is not success", partialHistory, []string{}, notObserved, 0, 0, 0},
		{"observation count boundary", completeHistory, slices.Repeat([]string{receiptA}, maxEvents), satisfied, 1, maxEvents - 1, 0},
		{"label length boundary", completeHistory, []string{strings.Repeat("r", 128)}, satisfied, 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := retryEffectsInput{Version: schemaVersion, History: tc.history, Receipts: tc.receipts}
			raw, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := CheckRetryEffects(t.Context(), bytes.NewReader(raw), &out); err != nil {
				t.Fatal(err)
			}
			want := retryEffectsReport{Version: schemaVersion, Evidence: evidenceKind, History: tc.history,
				Rule: retryEffectsRule, Observations: len(tc.receipts), DistinctEffects: tc.distinct,
				RepeatedObservations: tc.repeats, FirstViolationObservation: tc.first, Outcome: tc.want}
			var got retryEffectsReport
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil || got != want {
				t.Fatalf("want %+v, got %s (%v)", want, out.Bytes(), err)
			}
			if bytes.Contains(out.Bytes(), []byte(receiptA)) ||
				(want.FirstViolationObservation == noEffects && bytes.Contains(out.Bytes(), []byte("first_violation_observation"))) {
				t.Fatalf("unexpected output: %s", out.Bytes())
			}
		})
	}
}

func TestRetryEffectsRejectsInvalidInputWithoutReport(t *testing.T) {
	for _, raw := range []string{
		`null`, `[]`, `{}`, `{"version":1,"history":"partial"}`,
		retryPrefix + `null}`, retryPrefix + `{}}`, retryPrefix + `[null]}`, retryPrefix + `[0]}`,
		retryPrefix + `[""]}`, retryPrefix + `["not a label"]}`, retryPrefix + `["réservation"]}`,
		retryPrefix + `["\ud800"]}`, retryPrefix + "[\"\xff\"]}",
		retryPrefix + `["` + strings.Repeat("r", 129) + `"]}`,
		retryPrefix + `[` + strings.Repeat(`"r",`, maxEvents) + `"r"]}`,
		retryPrefix + `["reservation-a","reservation-b",""]}`,
		retryPrefix + `[],"operation":"different"}`, retryPrefix + `[],"committed_receipts":[]}`,
		retryPrefix + `[],"rules":[]}`, retryPrefix + `[]}{}`,
		retryPrefix + `[]}` + strings.Repeat(" ", maxInputBytes),
		`{"version":2,"history":"partial","committed_receipts":[]}`,
		`{"version":1,"history":"Partial","committed_receipts":[]}`,
		`{"version":1,"version":1,"history":"partial","committed_receipts":[]}`,
	} {
		var out bytes.Buffer
		if err := CheckRetryEffects(t.Context(), strings.NewReader(raw), &out); !errors.Is(err, errRetryEffects) || out.Len() != 0 {
			t.Fatalf("invalid input size %d: output=%s err=%v", len(raw), out.Bytes(), err)
		}
	}
}

func TestRetryEffectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	err := CheckRetryEffects(ctx, strings.NewReader(retryPrefix+retriedEffects+"}"), &out)
	if !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("cancelled check: output=%s err=%v", out.Bytes(), err)
	}
}

func FuzzRetryEffects(f *testing.F) {
	f.Add([]byte(retryPrefix + retriedEffects + "}"))
	f.Add([]byte(retryPrefix + `[null]}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var out bytes.Buffer
		err := CheckRetryEffects(t.Context(), bytes.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid input produced a report")
			}
			return
		}
		var result retryEffectsReport
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Outcome != result.verdict() ||
			result.DistinctEffects+result.RepeatedObservations != result.Observations ||
			result.Observations > maxEvents || result.FirstViolationObservation > result.Observations {
			t.Fatalf("inconsistent report %s: %v", out.Bytes(), err)
		}
	})
}
