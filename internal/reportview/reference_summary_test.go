// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
)

func TestReferenceSummary(t *testing.T) {
	cases := []struct {
		name  string
		input []event.Finding
		want  referenceSummary
	}{
		{name: "empty", input: []event.Finding{}, want: referenceSummary{}},
		{name: "mixed", input: []event.Finding{
			{Reference: event.Present}, {Reference: event.Unavailable}, {Reference: event.Unchecked}, {},
		}, want: referenceSummary{Total: 4, Present: 1, Unavailable: 1, Unchecked: 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := summarizeReferences(tc.input); got != tc.want {
				t.Fatalf("summary = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestHTMLShowsRecordedReferenceCounts(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{
		{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Present},
		{Rule: markdownRule, Path: "notes.txt", Line: 1, Reference: event.Unavailable},
		{Rule: markdownRule, Path: "another.txt", Line: 2, Reference: event.Unchecked},
	}}
	var output bytes.Buffer
	if err := HTML(&output, entry); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<dt>Recorded candidates</dt><dd>3</dd>",
		"<dt>File present</dt><dd>1</dd>",
		"<dt>File unavailable</dt><dd>1</dd>",
		"<dt>File not checked</dt><dd>1</dd>",
		"not confirmed vulnerabilities or a release decision",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report missing %q", want)
		}
	}
	if strings.Contains(output.String(), "<img>") || !strings.Contains(output.String(), "&lt;img&gt;") {
		t.Fatal("report did not escape file name")
	}
}
