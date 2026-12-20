// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	fixtureRepository = "example/project"
	fixturePolicy     = "release-policy-v1"
	fixtureProducer   = "review"
	fixtureConfig     = "configuration"
	fixtureSource     = "source"
	fixtureScopeOther = "unrelated"
	fixtureAge        = time.Hour
)

func TestEvaluateRevisionCases(t *testing.T) {
	in := fixtureInput()
	in.Receipts[0].State = EvidenceDefect
	in.Receipts[1].State = EvidenceUnknown
	want := Decision{Outcome: HoldForFix, Reasons: []Reason{
		{Check: fixtureConfig, Code: ConfirmedDefect},
		{Check: fixtureSource, Code: IndeterminateReceipt},
	}}
	assertDecision(t, Evaluate(in), want)
	in.Receipts[0], in.Receipts[1] = in.Receipts[1], in.Receipts[0]
	assertDecision(t, Evaluate(in), want)
	in.Receipts[0].State = EvidenceSatisfied
	in.Receipts[1].State = EvidenceUnknown
	assertDecision(t, Evaluate(in), Decision{Outcome: HoldForEvidence, Reasons: []Reason{{Check: fixtureConfig, Code: IndeterminateReceipt}}})
	old := in.Receipts[1]
	in.Subject.Revision = strings.Repeat("b", revisionWidth)
	in.At = in.At.Add(fixtureAge)
	for i, check := range in.Policy.Required {
		in.Receipts[i] = Receipt{Subject: in.Subject, PolicyRevision: in.Policy.Revision, Check: check, ObservedAt: in.At, State: EvidenceSatisfied}
	}
	assertDecision(t, Evaluate(in), Decision{Outcome: Pass})
	in.Receipts[0] = old
	assertDecision(t, Evaluate(in), Decision{Outcome: HoldForEvidence, Reasons: []Reason{{Check: fixtureConfig, Code: MisboundReceipt}}})
}

func TestEvaluateIncompleteEvidence(t *testing.T) {
	tests := []struct {
		name   string
		revise func(*Input)
		reason Reason
	}{
		{"empty policy", func(in *Input) { in.Policy.Required = nil }, Reason{Code: InvalidInput}},
		{"duplicate requirement", func(in *Input) { in.Policy.Required = append(in.Policy.Required, in.Policy.Required[0]) }, Reason{Code: InvalidInput}},
		{"missing", func(in *Input) { in.Receipts = in.Receipts[1:] }, Reason{Check: fixtureConfig, Code: MissingReceipt}},
		{"duplicate", func(in *Input) { in.Receipts = append(in.Receipts, in.Receipts[0]) }, Reason{Check: fixtureConfig, Code: DuplicateReceipt}},
		{"wrong repository", func(in *Input) { in.Receipts[0].Subject.Repository = fixtureScopeOther }, Reason{Check: fixtureConfig, Code: MisboundReceipt}},

		{"future", func(in *Input) { in.Receipts[0].ObservedAt = in.At.Add(time.Nanosecond) }, Reason{Check: fixtureConfig, Code: UnfreshReceipt}},
		{"expired", func(in *Input) { in.Receipts[0].ObservedAt = in.At.Add(-fixtureAge) }, Reason{Check: fixtureConfig, Code: UnfreshReceipt}},
		{"wrong producer", func(in *Input) { in.Receipts[0].Check.Producer = fixtureScopeOther }, Reason{Check: fixtureConfig, Code: MisboundReceipt}},
		{"wrong scope", func(in *Input) { in.Receipts[0].Check.Scope = fixtureScopeOther }, Reason{Check: fixtureConfig, Code: MisboundReceipt}},
		{"wrong policy", func(in *Input) { in.Receipts[0].PolicyRevision = fixtureScopeOther }, Reason{Check: fixtureConfig, Code: MisboundReceipt}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			in := fixtureInput()
			test.revise(&in)
			assertDecision(t, Evaluate(in), Decision{Outcome: HoldForEvidence, Reasons: []Reason{test.reason}})
		})
	}
	conflict := fixtureInput()
	defect := conflict.Receipts[0]
	defect.State = EvidenceDefect
	conflict.Receipts = append(conflict.Receipts, defect)
	assertDecision(t, Evaluate(conflict), Decision{Outcome: HoldForFix, Reasons: []Reason{
		{Check: fixtureConfig, Code: DuplicateReceipt},
		{Check: fixtureConfig, Code: ConfirmedDefect},
	}})
	if (Decision{}).Outcome == Pass || Evaluate(Input{}).Outcome == Pass {
		t.Fatal("empty state cannot pass")
	}
}

func fixtureInput() Input {
	subject := Subject{Repository: fixtureRepository, Revision: strings.Repeat("a", revisionWidth)}
	at := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	checks := []Check{
		{Name: fixtureConfig, Scope: fixtureConfig, Producer: fixtureProducer},
		{Name: fixtureSource, Scope: fixtureSource, Producer: fixtureProducer},
	}
	receipts := make([]Receipt, 0, len(checks))
	for _, check := range checks {
		receipts = append(receipts, Receipt{Subject: subject, PolicyRevision: fixturePolicy, Check: check, ObservedAt: at, State: EvidenceSatisfied})
	}
	return Input{Subject: subject, At: at, Policy: Policy{Revision: fixturePolicy, MaxAge: fixtureAge, Required: checks}, Receipts: receipts}
}

func assertDecision(t *testing.T, got, want Decision) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decision = %#v, want %#v", got, want)
	}
}
