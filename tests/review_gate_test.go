// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const reviewGateCommand = "review-gate"

func TestReviewGate(t *testing.T) {
	journal := portableJournal(t, portableCasePath)
	trimmed := strings.TrimSuffix(journal, "\n")
	incomplete := trimmed[:strings.LastIndex(trimmed, "\n")+1]
	for _, tc := range []struct {
		name, budget, input string
		code                int
	}{
		{"over budget", "0", journal, 4},
		{"equal", "1", journal, 0},
		{"under budget", "2", journal, 0},
		{"incomplete", "1", incomplete, 1},
		{"missing record terminator", "1", trimmed, 1},
		{"extra data", "1", journal + "extra\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			code := cli.Run(t.Context(), []string{reviewGateCommand, tc.budget}, strings.NewReader(tc.input), &out, &stderr)
			if code != tc.code || out.Len() != 0 || (stderr.Len() == 0) != (tc.code == 0) {
				t.Fatalf("got exit %d, stdout %q, stderr %q", code, &out, &stderr)
			}
		})
	}
}

func TestReviewGateRejectsInvalidBudgetBeforeReading(t *testing.T) {
	for _, budget := range []string{"-1", "+1", "1.0", "4294967296", ""} {
		if code := cli.Run(t.Context(), []string{reviewGateCommand, budget}, blockedInput{}, io.Discard, io.Discard); code != 2 {
			t.Fatalf("budget %q returned exit %d", budget, code)
		}
	}
}
