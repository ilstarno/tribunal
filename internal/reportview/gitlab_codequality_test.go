// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"uuid"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	gitLabTestStart   uint32 = 17
	gitLabTestPath           = "subdir/a #日本 café%25.go"
	gitLabFixtureRule        = "fixture-rule"
)

func TestGitLabCodeQualityProjectionAndStableIdentity(t *testing.T) {
	file := event.Finding{Rule: gitLabFixtureRule, Path: gitLabTestPath, Line: gitLabTestStart}
	moved := file
	moved.Line++
	entry := event.Checkpoint{Stage: event.Record, Review: uuid.UUID{1}, Findings: []event.Finding{moved, file, file}}
	var out bytes.Buffer
	if err := GitLabCodeQuality(&out, entry); err != nil {
		t.Fatal(err)
	}
	first := out.String()
	var issues []gitLabCodeQualityIssue
	if err := json.Unmarshal(out.Bytes(), &issues, json.RejectUnknownMembers(true)); err != nil || len(issues) != 2 {
		t.Fatalf("unexpected reports: %v %s", err, &out)
	}
	for i, occurrence := range []event.Finding{file, moved} {
		want, err := casefile.New(occurrence.Rule, occurrence.Path, occurrence.Line)
		if err != nil || issues[i].Description != gitLabIssueDescription || issues[i].Severity != gitLabInformational ||
			issues[i].CheckName != want.Rule || issues[i].Fingerprint != want.ID ||
			issues[i].Location.Path != want.Path || issues[i].Location.Lines.Begin != want.Line {
			t.Fatalf("unexpected candidate %v, %v", issues[i], err)
		}
	}
	if issues[0].Fingerprint == issues[1].Fingerprint {
		t.Fatal("different lines shared a fingerprint")
	}
	entry.Review = uuid.UUID{2}
	entry.Findings = []event.Finding{file, moved}
	out.Reset()
	if err := GitLabCodeQuality(&out, entry); err != nil || out.String() != first {
		t.Fatalf("fingerprint shifted with review: %v, %q", err, &out)
	}
}

func TestGitLabCodeQualityBoundaries(t *testing.T) {
	var out bytes.Buffer
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	if err := GitLabCodeQuality(&out, entry); err != nil || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty report: %v, %q", err, &out)
	}
	out.Reset()
	entry.Stage = event.Docket
	if err := GitLabCodeQuality(&out, entry); !errors.Is(err, errReportCheckpoint) || out.Len() != 0 {
		t.Fatalf("nonterminal: %v, %q", err, &out)
	}
	entry.Stage = event.Record
	entry.Findings = []event.Finding{{Rule: gitLabFixtureRule, Path: "../outside.txt", Line: 1}}
	if err := GitLabCodeQuality(&out, entry); !errors.Is(err, casefile.ErrInvalidFinding) || out.Len() != 0 {
		t.Fatalf("invalid coordinate: %v, %q", err, &out)
	}
	entry.Findings[0].Path = "a.go"
	entry.Findings[0].Line = math.MaxUint32
	if err := GitLabCodeQuality(&out, entry); err != nil || !strings.Contains(out.String(), "4294967295") {
		t.Fatalf("largest recorded line not preserved: %v, %q", err, &out)
	}
	if err := GitLabCodeQuality(gitLabShortWriter{}, entry); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
}

type gitLabShortWriter struct{}

func (gitLabShortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
