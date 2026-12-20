// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cyclonedxvex

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	outerStart            = `{"bomFormat":"CycloneDX","specVersion":"1.6","vulnerabilities":[`
	outerEnd              = `]}`
	resolvedFixture       = `{"id":"private id","analysis":{"state":"resolved"}}`
	pedigreeFixture       = `{"analysis":{"state":"resolved_with_pedigree"}}`
	exploitabilityFixture = `{"analysis":{"state":"exploitable"}}`
	triageFixture         = `{"analysis":{"state":"in_triage"}}`
	falsePositiveFixture  = `{"analysis":{"state":"false_positive"}}`
	notAffectedFixture    = `{"analysis":{"state":"not_affected"}}`
	noStateFixture        = `{"analysis":{"detail":"private rationale"}}`
	noAnalysisFixture     = `{"affects":[{"ref":"private product"}]}`
	combinedFixture       = outerStart + resolvedFixture + "," + pedigreeFixture + "," + exploitabilityFixture + "," + triageFixture + "," +
		falsePositiveFixture + "," + notAffectedFixture + "," + noStateFixture + "," + noAnalysisFixture + outerEnd
	expectedReport      = `{"version":1,"profile":"cyclonedx-vex-1.6","vulnerability_count":8,"declared_state_counts":{"resolved":1,"resolved_with_pedigree":1,"exploitable":1,"in_triage":1,"false_positive":1,"not_affected":1,"not_stated":2},"assessment":"unverified"}`
	expectedEmptyReport = `{"version":1,"profile":"cyclonedx-vex-1.6","vulnerability_count":0,"declared_state_counts":{"resolved":0,"resolved_with_pedigree":0,"exploitable":0,"in_triage":0,"false_positive":0,"not_affected":0,"not_stated":0},"assessment":"unverified"}`
)

func TestCycloneDXVEXDeclaredStates(t *testing.T) {
	cases := []struct{ input, expected string }{
		{combinedFixture, expectedReport},
		{outerStart + outerEnd, expectedEmptyReport},
		{strings.Replace(combinedFixture, resolvedFixture+","+pedigreeFixture, pedigreeFixture+","+resolvedFixture, 1), expectedReport},
	}
	for _, tc := range cases {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(tc.input), &out); err != nil || strings.TrimSpace(out.String()) != tc.expected {
			t.Fatalf("unexpected result: %v, %q", err, &out)
		}
	}
}

func TestCycloneDXVEXRejectsInvalid(t *testing.T) {
	bad := []string{
		`{"bomFormat":"CycloneDX","specVersion":"1.6"}`,
		`{"bomFormat":"CycloneDX","specVersion":"1.6","vulnerabilities":null}`,
		`{"bomFormat":"CycloneDX","specVersion":"1.6","vulnerabilities":{}}`,
		outerStart + `null` + outerEnd,
		outerStart + `[]` + outerEnd,
		outerStart + `{"analysis":null}` + outerEnd,
		outerStart + `{"analysis":[]}` + outerEnd,
		outerStart + `{"analysis":{"state":null}}` + outerEnd,
		outerStart + `{"analysis":{"state":true}}` + outerEnd,
		outerStart + `{"analysis":{"state":"not_stated"}}` + outerEnd,
		outerStart + `{"analysis":{"state":"unknown"}}` + outerEnd,
		outerStart + `{"analysis":{"state":"Resolved"}}` + outerEnd,
		outerStart + `{"analysis":{"state":"resolved","State":"resolved"}}` + outerEnd,
		outerStart + `{"analysis":{"state":"resolved","state":"resolved"}}` + outerEnd,
		outerStart + `{"Analysis":{"state":"resolved"}}` + outerEnd,
		outerStart + `{"analysis":{"ignored":{"key":1,"key":2}}}` + outerEnd,
		strings.Replace(combinedFixture, "private rationale", "\xff", 1),
		strings.Replace(combinedFixture, `"specVersion":"1.6"`, `"specVersion":1.6`, 1),
		strings.Replace(combinedFixture, `"specVersion":"1.6"`, `"spec_version":"1.6","specVersion":"1.6"`, 1),
		strings.Replace(combinedFixture, `"specVersion":"1.6"`, `"specVersion":"1.7"`, 1),
		strings.Replace(combinedFixture, `"bomFormat":"CycloneDX"`, `"bomFormat":"cyclonedx"`, 1),
		combinedFixture + `{}`,
	}
	for _, input := range bad {
		reject(t, input)
	}
}

func TestCycloneDXVEXBoundsAndCancellation(t *testing.T) {
	bound := combinedFixture + strings.Repeat(" ", maxInputBytes-len(combinedFixture))
	byCount := outerStart + strings.Repeat(resolvedFixture+",", maxVulnerabilities-1) + resolvedFixture
	for _, input := range []string{bound, byCount + outerEnd} {
		if err := Inspect(t.Context(), strings.NewReader(input), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	reject(t, bound+" ")
	reject(t, byCount+","+resolvedFixture+outerEnd)
	reject(t, strings.TrimSuffix(combinedFixture, "}")+`,"ignored":`+strings.Repeat("[", maxInputDepth)+`null`+strings.Repeat("]", maxInputDepth)+"}")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Inspect(ctx, strings.NewReader(combinedFixture), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Inspect(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
		t.Fatalf("expected clean refusal, got %v and %q", err, &out)
	}
}

func FuzzInspectCycloneDXVEX(f *testing.F) {
	f.Add(combinedFixture)
	f.Add(outerStart + outerEnd)
	f.Add(combinedFixture + `{}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(input), &out); err != nil {
			if !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("invalid refusal: %v, %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Assessment != unverified ||
			result.Profile != reportProfile || result.VulnerabilityCount < 0 || result.VulnerabilityCount > maxVulnerabilities {
			t.Fatalf("invalid result: %v, %q", err, &out)
		}
	})
}
