// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	reviewDeltaGateCommand  = "review-delta-gate"
	noCandidateBudget       = "0"
	singleCandidateBudget   = "1"
	maxCandidateBudget      = "4294967295"
	budgetExceededExit      = 4
	deltaBudgetExceededText = "tribunal: current-only candidate budget exceeded: 1 > 0\n"
)

func TestReviewDeltaGateUsesCurrentOnlyCoordinates(t *testing.T) {
	shared := event.Finding{Rule: caseRule, Path: unicodeCasePath, Line: caseLine}
	before := event.Finding{Rule: caseRule, Path: absentPath, Line: caseLine}
	after := event.Finding{Rule: caseRule, Path: absentPath, Line: movedLine}
	base := deltaJournal(t, []event.Finding{shared, before}, event.Present)
	current := deltaJournal(t, []event.Finding{shared, after}, event.Unavailable)
	same := deltaJournal(t, []event.Finding{shared, before}, event.Unavailable)
	sharedOnly := deltaJournal(t, []event.Finding{shared}, event.Unavailable)
	empty := deltaJournal(t, []event.Finding{}, event.Unavailable)
	for _, tc := range []struct {
		baseline, current, budget, stderr string
		expected                          int
	}{
		{base, current, singleCandidateBudget, "", 0},
		{base, current, maxCandidateBudget, "", 0},
		{base, current, noCandidateBudget, deltaBudgetExceededText, budgetExceededExit},
		{base, same, noCandidateBudget, "", 0},
		{base, sharedOnly, noCandidateBudget, "", 0},
		{empty, empty, noCandidateBudget, "", 0},
	} {
		args := []string{reviewDeltaGateCommand, tc.budget}
		var out, err bytes.Buffer
		code := cli.Run(t.Context(), args, strings.NewReader(tc.baseline+deltaSeparator+tc.current), &out, &err)
		if code != tc.expected || out.Len() != 0 || err.String() != tc.stderr {
			t.Fatalf("code %d, stdout %q, stderr %q", code, &out, &err)
		}
	}
}

func TestReviewDeltaGateRejectsMalformedBeforeVerdict(t *testing.T) {
	const executionFailure = 1
	base := deltaJournal(t, []event.Finding{}, event.Unavailable)
	current := deltaJournal(t, []event.Finding{{Rule: caseRule, Path: unicodeCasePath, Line: caseLine}}, event.Unavailable)
	args := []string{reviewDeltaGateCommand, noCandidateBudget}
	for _, input := range []string{
		base + current, base + deltaSeparator + current + deltaSeparator,
		base + deltaSeparator + strings.TrimSuffix(current, deltaSeparator),
		strings.Replace(base, `"docket"`, `"record"`, 1) + deltaSeparator + current,
	} {
		var out, err bytes.Buffer
		if code := cli.Run(t.Context(), args, strings.NewReader(input), &out, &err); code != executionFailure ||
			out.Len() != 0 || err.Len() == 0 || strings.Contains(err.String(), unicodeCasePath) || strings.Contains(err.String(), "budget exceeded") {
			t.Fatalf("code %d, stdout %q, stderr %q", code, &out, &err)
		}
	}
}

func TestReviewDeltaGateRejectsBudgetBeforeReading(t *testing.T) {
	const usageExit = 2
	for _, args := range [][]string{
		{reviewDeltaGateCommand},
		{reviewDeltaGateCommand, "-1"},
		{reviewDeltaGateCommand, "1.0"},
		{reviewDeltaGateCommand, "4294967296"},
		{reviewDeltaGateCommand, noCandidateBudget, "extra"},
	} {
		var out, err bytes.Buffer
		if code := cli.Run(t.Context(), args, blockedInput{}, &out, &err); code != usageExit || out.Len() != 0 || err.Len() == 0 {
			t.Fatalf("code %d, stdout %q, stderr %q", code, &out, &err)
		}
	}
}
