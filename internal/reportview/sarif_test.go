// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/ingest"
)

const (
	fixturePath  = "src/note #% café.go"
	fixtureRule  = "vendor/check"
	fixtureLine  = 13
	sarifFixture = `{"$schema":"https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json","version":"2.1.0","runs":[{"tool":{"driver":{"name":"Tribunal"}},"results":[{"ruleId":"vendor/check","kind":"review","level":"none","message":{"text":"Unverified review candidate. Human review is required."},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/note%20%23%25%20caf%C3%A9.go"},"region":{"startLine":13}}}]}]}]}`
)

func TestSARIFReviewOnly(t *testing.T) {
	checkpoint := event.Checkpoint{
		Stage: event.Record,
		Findings: []event.Finding{{
			Rule: fixtureRule, Path: fixturePath, Line: fixtureLine, Reference: event.Unavailable,
		}},
	}
	var rendered, docket bytes.Buffer
	if err := SARIF(&rendered, checkpoint); err != nil {
		t.Fatal(err)
	}
	if got := rendered.String(); got != sarifFixture {
		t.Fatalf("SARIF changed: %s", got)
	}
	if err := ingest.SARIF(t.Context(), bytes.NewReader(rendered.Bytes()), &docket); err != nil {
		t.Fatal(err)
	}
	type finding struct {
		Rule string `json:"rule"`
		Path string `json:"path"`
		Line uint32 `json:"line"`
	}
	var parsed struct {
		Findings []finding `json:"findings"`
	}
	if err := json.Unmarshal(docket.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	want := finding{Rule: fixtureRule, Path: fixturePath, Line: fixtureLine}
	if len(parsed.Findings) != 1 || parsed.Findings[0] != want {
		t.Fatalf("round-trip failed: %s", docket.Bytes())
	}
}

func TestSARIFEmptyReport(t *testing.T) {
	var rendered bytes.Buffer
	if err := SARIF(&rendered, event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(rendered.Bytes(), []byte(`"results":[]`)) {
		t.Fatalf("want an empty results array: %s", rendered.Bytes())
	}
}

func TestSARIFRejectsBeforeWriting(t *testing.T) {
	cases := map[string]event.Checkpoint{
		"nil findings": {Stage: event.Record},
		"not terminal": {Stage: event.Evidence, Findings: []event.Finding{}},
		"over limits":  {Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings+1)},
		"relative escape": {
			Stage: event.Record,
			Findings: []event.Finding{
				{Rule: fixtureRule, Path: fixturePath, Line: fixtureLine},
				{Rule: fixtureRule, Path: "../outside.go", Line: fixtureLine},
			},
		},
	}
	for name, checkpoint := range cases {
		t.Run(name, func(t *testing.T) {
			var rendered bytes.Buffer
			if err := SARIF(&rendered, checkpoint); err == nil || rendered.Len() != 0 {
				t.Fatalf("err=%v output=%q", err, rendered.Bytes())
			}
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestSARIFPropagatesWriterError(t *testing.T) {
	record := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	if err := SARIF(brokenWriter{}, record); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("want closed pipe, got %v", err)
	}
}
