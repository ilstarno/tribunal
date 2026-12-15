// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	replayMarkdownCommand = "replay-markdown"
	reviewIDLine          = "Review: "
)

func TestMarkdownExportUsesRecordedCases(t *testing.T) {
	log := disclosureJournal(t)
	args := []string{replayMarkdownCommand}
	out := runOK(t, args, log)
	present := disclosureCase(t, draftSourcePath, draftSourceLine)
	unavailable := disclosureCase(t, draftOtherPath, draftOtherLine)
	for _, text := range []string{string(present.ID), string(unavailable.ID), draftSourcePath, draftOtherPath, "File present", "File unavailable"} {
		if !strings.Contains(out, text) {
			t.Fatal(out)
		}
	}
	if !strings.Contains(strings.ToLower(out), "unverified") || strings.Contains(out, draftPrivateBody) ||
		!strings.Contains(out, "\n"+reviewIDLine) || out != runOK(t, args, log) {
		t.Fatal(out)
	}
	runRejected(t, args, log[:len(log)-1])
	runRejected(t, args, log+"{}\n")
}
