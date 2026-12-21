// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

const emptySession = `{"version":1,"answers":[]}`

func TestIntakeKeepsUnknownsAfterLastQuestion(t *testing.T) {
	catalog := questions()
	start := runIntake(t, input{Version: schemaVersion, Answers: []answer{}})
	if start.Status != answering || start.Next == nil || start.Next.ID != consequences || len(start.Unknown) != 0 {
		t.Fatalf("unexpected initial report: %+v", start)
	}
	state := input{Version: schemaVersion, Answers: []answer{{Question: consequences, State: unknown}}}
	second := runIntake(t, state)
	if second.Next == nil || second.Next.ID != actions || !slices.Equal(second.Unknown, []questionID{consequences}) {
		t.Fatalf("unknown did not advance the question: %+v", second)
	}
	for _, field := range catalog[1:] {
		state.Answers = append(state.Answers, answer{Question: field.ID, State: selected, Choices: field.Options[:1]})
	}
	last := runIntake(t, state)
	if last.Next != nil || last.Status != needsInput || !slices.Equal(last.Unknown, []questionID{consequences}) {
		t.Fatalf("the unanswered consequence got lost: %+v", last)
	}
	state.Answers[0] = answer{Question: consequences, State: selected, Choices: catalog[0].Options[:1]}
	updated := runIntake(t, state)
	if updated.Next != nil || updated.Status != recorded || len(updated.Unknown) != 0 {
		t.Fatalf("updated response was not reflected: %+v", updated)
	}
	firstBytes, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(state.Answers)
	reversed := runIntake(t, state)
	secondBytes, err := json.Marshal(reversed)
	if err != nil || !bytes.Equal(firstBytes, secondBytes) {
		t.Fatalf("answer order changed the report: %.128s %.128s %v", firstBytes, secondBytes, err)
	}
}

func runIntake(t *testing.T, state input) report {
	t.Helper()
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Ask(t.Context(), bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var result report
	if err := json.Unmarshal(output.Bytes(), &result, json.RejectUnknownMembers(true)); err != nil || result.Assessment != assessment {
		t.Fatalf("unexpected report %s: %v", output.Bytes(), err)
	}
	return result
}

func TestIntakeRejectsMalformedAnswersWithoutOutput(t *testing.T) {
	for name, raw := range map[string]string{
		"version":                          `{"version":2,"answers":[]}`,
		"null":                             `{"version":1,"answers":null}`,
		"unset":                            `{"version":1}`,
		"unknown member":                   `{"version":1,"answers":[],"notes":"do not echo"}`,
		"duplicate member":                 `{"version":1,"answers":[],"answers":[]}`,
		"trailing content":                 emptySession + `{}`,
		"unknown question":                 `{"version":1,"answers":[{"question":"unrecognized","state":"unknown"}]}`,
		"unknown state":                    `{"version":1,"answers":[{"question":"consequences","state":"passed"}]}`,
		"duplicate question":               `{"version":1,"answers":[{"question":"consequences","state":"unknown"},{"question":"consequences","state":"unknown"}]}`,
		"null choices":                     `{"version":1,"answers":[{"question":"authority","state":"unknown","choices":null}]}`,
		"choices on unknown":               `{"version":1,"answers":[{"question":"consequences","state":"unknown","choices":["financial-loss"]}]}`,
		"not applicable on required":       `{"version":1,"answers":[{"question":"evidence","state":"not-applicable"}]}`,
		"selected without choices":         `{"version":1,"answers":[{"question":"consequences","state":"selected"}]}`,
		"choices for a different question": `{"version":1,"answers":[{"question":"consequences","state":"selected","choices":["database"]}]}`,
		"duplicate choices":                `{"version":1,"answers":[{"question":"entry-points","state":"selected","choices":["api","api"]}]}`,
		"byte bound":                       emptySession + strings.Repeat(" ", maxInputBytes),
		"depth bound":                      strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1),
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Ask(t.Context(), strings.NewReader(raw), &out); err != errInput || out.Len() != 0 {
				t.Fatalf("err=%v out=%q", err, out.Bytes())
			}
		})
	}
}

func TestIntakeRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := Ask(ctx, strings.NewReader(emptySession), &out); err != context.Canceled || out.Len() != 0 {
		t.Fatalf("err=%v out=%q", err, out.Bytes())
	}
}

func FuzzIntake(f *testing.F) {
	f.Add([]byte(emptySession))
	f.Add([]byte(`{"version":1,"answers":[{"question":"authority","state":"not-applicable"}]}`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		var out bytes.Buffer
		if err := Ask(t.Context(), bytes.NewReader(payload), &out); err != nil && out.Len() != 0 {
			t.Fatalf("partial report on error: %q", out.Bytes())
		}
	})
}
