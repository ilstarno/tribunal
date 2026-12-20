// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
	"uuid"

	"github.com/ilstarno/tribunal/internal/cli"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/store"
)

const (
	reviewDeltaCommand = "review-delta"
	deltaSeparator     = "\n"
	movedLine          = caseLine + 1
	addedPath          = "src/added.go"
	absentPath         = "src/missing.go"
)

func TestReviewDeltaCLI(t *testing.T) {
	shared := event.Finding{Rule: caseRule, Path: unicodeCasePath, Line: caseLine}
	removed := event.Finding{Rule: caseRule, Path: absentPath, Line: caseLine}
	moved := event.Finding{Rule: caseRule, Path: absentPath, Line: movedLine}
	added := event.Finding{Rule: caseRule, Path: addedPath, Line: caseLine}
	baseline := deltaJournal(t, []event.Finding{shared, removed}, event.Present)
	current := deltaJournal(t, []event.Finding{shared, added, moved}, event.Unavailable)
	args := []string{reviewDeltaCommand}
	input := baseline + deltaSeparator + current
	out := runOK(t, args, input)
	var result struct {
		Version      int               `json:"version"`
		CurrentOnly  []deltaCoordinate `json:"current_only"`
		BaselineOnly []deltaCoordinate `json:"baseline_only"`
		Shared       []deltaCoordinate `json:"shared"`
	}
	if err := json.Unmarshal([]byte(out), &result, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if result.Version != 1 || len(result.CurrentOnly) != 2 || len(result.BaselineOnly) != 1 || len(result.Shared) != 1 ||
		result.CurrentOnly[0] != (deltaCoordinate{caseRule, addedPath, caseLine}) ||
		result.CurrentOnly[1] != (deltaCoordinate{caseRule, absentPath, movedLine}) ||
		result.BaselineOnly[0] != (deltaCoordinate{caseRule, absentPath, caseLine}) ||
		result.Shared[0] != (deltaCoordinate{caseRule, unicodeCasePath, caseLine}) {
		t.Fatal(out)
	}
	if out != runOK(t, args, input) || strings.Contains(out, "reference") {
		t.Fatal("unexpected delta report changes or evidence")
	}
	empty := deltaJournal(t, []event.Finding{}, event.Unavailable)
	const noCoordinates = `{"version":1,"current_only":[],"baseline_only":[],"shared":[]}`
	if got := strings.TrimSpace(runOK(t, args, empty+deltaSeparator+empty)); got != noCoordinates {
		t.Fatal(got)
	}
	runRejected(t, args, baseline+deltaSeparator+current+deltaSeparator)
}

type deltaCoordinate struct {
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line uint32 `json:"line"`
}

func TestReviewDeltaRefusesExtraArgsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	if code := cli.Run(t.Context(), []string{reviewDeltaCommand, "input.ndjson"}, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}

func deltaJournal(t *testing.T, findings []event.Finding, verified event.Reference) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "checks.ndjson")
	journal, err := store.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Findings: findings}
	for _, stage := range []event.Stage{event.Docket, event.Evidence, event.Record} {
		entry.Stage = stage
		for i := range findings {
			findings[i].Reference = event.Unchecked
			if stage != event.Docket {
				findings[i].Reference = verified
			}
		}
		if err := journal.Append(t.Context(), entry); err != nil {
			_ = journal.Close()
			t.Fatal(err)
		}
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	return read(t, path)
}
