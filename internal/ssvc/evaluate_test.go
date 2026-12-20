// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ssvc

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
	decisionRows        = exploitationCount * automatableCount * impactCount * missionCount
	coordinatorOutcomes = "TTTTTRTTATTA" + "TTRTRATTATRA" + "TTATACAACACC"
	validInput          = `{"exploitation":"none","automatable":"no","technical_impact":"total","mission_and_well_being_impact":"high"}`
)

func TestCISACoordinatorOfficialRows(t *testing.T) {
	// pinned row order: https://github.com/CERTCC/SSVC/blob/d65fa668eb51c63a090b2b2c4dfa975338b2475a/data/csv/cisa/cisa_coordinator_2_0_3.csv
	outcomes := map[byte]decision{'T': track, 'R': trackClosely, 'A': attend, 'C': act}
	if len(coordinatorOutcomes) != decisionRows {
		t.Fatalf("test vector has %d rows, want %d", len(coordinatorOutcomes), decisionRows)
	}
	row := 0
	for _, exploitation := range []string{"none", "public poc", "active"} {
		for _, automatable := range []string{"no", "yes"} {
			for _, impact := range []string{"partial", "total"} {
				for _, mission := range []string{"low", "medium", "high"} {
					expected, ok := outcomes[coordinatorOutcomes[row]]
					if !ok {
						t.Fatalf("unknown test outcome for row %d", row)
					}
					checkDeclaredDecision(t, exploitation, automatable, impact, mission, expected)
					row++
				}
			}
		}
	}
	if row != decisionRows {
		t.Fatalf("checked %d rows, want %d", row, decisionRows)
	}
}

func checkDeclaredDecision(t *testing.T, exploitation, automatable, impact, mission string, expected decision) {
	t.Helper()
	wire, err := json.Marshal(map[string]string{exploitationKey: exploitation, automatableKey: automatable, impactKey: impact, missionKey: mission})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Evaluate(t.Context(), bytes.NewReader(wire), &out); err != nil {
		t.Fatal(err)
	}
	var result report
	want := report{Version: reportVersion, Profile: profile, Decision: expected, Basis: callerDeclared}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result != want {
		t.Fatalf("input %s: got %+v, error %v", wire, result, err)
	}
}

func TestCISACoordinatorRejectsInvalidInput(t *testing.T) {
	tests := []string{
		`null`, `[]`, `{}`, "",
		validInput + ` {}`,
		validInput + strings.Repeat(" ", maxInputBytes),
		strings.Replace(validInput, `"none"`, `"None"`, 1),
		strings.Replace(validInput, `"none"`, `"unknown"`, 1),
		strings.Replace(validInput, `"none"`, `"poc"`, 1),
		strings.Replace(validInput, `"no"`, `false`, 1),
		strings.Replace(validInput, `"total"`, `null`, 1),
		strings.Replace(validInput, `"high"`, "\""+"\xff"+"\"", 1),
		strings.Replace(validInput, `"high"`, `"very high"`, 1),
		strings.Replace(validInput, `"automatable":"no",`, "", 1),
		strings.Replace(validInput, `"automatable":"no"`, `"automatable":"no","automatable":"no"`, 1),
		strings.Replace(validInput, `"automatable":"no"`, `"automatable":"no","Automatable":"no"`, 1),
		strings.Replace(validInput, `"technical_impact":`, `"technical-impact":`, 1),
		strings.TrimSuffix(validInput, "}") + `,"reference":"https://example.invalid"}`,
	}
	for _, test := range tests {
		var out bytes.Buffer
		err := Evaluate(t.Context(), strings.NewReader(test), &out)
		if !errors.Is(err, errInput) || out.Len() != 0 {
			t.Fatalf("expected clean refusal: %v, %q", err, &out)
		}
	}
}

func TestCISACoordinatorInputBoundAndCancellation(t *testing.T) {
	bound := validInput + strings.Repeat(" ", maxInputBytes-len(validInput))
	if err := Evaluate(t.Context(), strings.NewReader(bound), io.Discard); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Evaluate(ctx, strings.NewReader(validInput), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzCISACoordinator(f *testing.F) {
	f.Add(validInput)
	f.Add(validInput + " []")
	f.Add(`{"exploitation":false}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := Evaluate(t.Context(), strings.NewReader(raw), &out)
		if err != nil {
			if !errors.Is(err, errInput) || out.Len() != 0 {
				t.Fatalf("unexpected refusal: %v and %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || !recognizedDecision(result.Decision) {
			t.Fatalf("unexpected output: %q, %v", &out, err)
		}
	})
}

func recognizedDecision(d decision) bool {
	switch d {
	case track, trackClosely, attend, act:
		return true
	default:
		return false
	}
}
