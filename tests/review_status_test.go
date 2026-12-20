// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

const reviewStatusCommand = "review-status"

func TestReviewStatusAfterInterruption(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	root := t.TempDir()
	report := runOK(t, []string{"verify", root, journal}, docket)
	log := read(t, journal)
	lines := strings.SplitAfter(strings.TrimSuffix(log, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected three checkpoints, got %d", len(lines))
	}
	first := lines[0]
	second := first + lines[1]
	cases := []struct{ contents, expected string }{
		{first, `{"version":1,"state":"incomplete","last_checkpoint":"docket","next_checkpoint":"evidence"}`},
		{second, `{"version":1,"state":"incomplete","last_checkpoint":"evidence","next_checkpoint":"record"}`},
		{log, `{"version":1,"state":"recorded","last_checkpoint":"record"}`},
	}
	for i, row := range cases {
		if got := strings.TrimSpace(runOK(t, []string{reviewStatusCommand}, row.contents)); got != row.expected {
			t.Fatalf("case %d: got %s, want %s", i, got, row.expected)
		}
	}
	for _, part := range []string{first, second} {
		runRejected(t, []string{replayCommand}, part)
		runRejected(t, []string{"review-gate", "0"}, part)
	}
	if runOK(t, []string{replayCommand}, log) != report {
		t.Fatal("report replay changed")
	}
	for _, invalid := range []string{"", "\n", second + lines[2][:len(lines[2])/2], first + first, log + first, strings.Replace(first, `"docket"`, `"record"`, 1)} {
		runRejected(t, []string{reviewStatusCommand}, invalid)
	}
}

func TestReviewStatusWithLegacyCheckpoint(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", t.TempDir(), journal}, docket)
	first, _, _ := strings.Cut(read(t, journal), "\n")
	var frame journalEnvelope
	if err := json.Unmarshal([]byte(first), &frame); err != nil {
		t.Fatal(err)
	}
	const expected = `{"version":1,"state":"incomplete","last_checkpoint":"docket","next_checkpoint":"evidence"}`
	if got := strings.TrimSpace(runOK(t, []string{reviewStatusCommand}, string(frame.Checkpoint)+"\n")); got != expected {
		t.Fatalf("unexpected legacy status: %s", got)
	}
}
