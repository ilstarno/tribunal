// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"testing"
)

func TestCombineDoesNotConfuseUnobservedRuleWithPass(t *testing.T) {
	for _, tc := range []struct {
		name   string
		first  outcome
		second outcome
		want   outcome
	}{
		{"all observed and satisfied", satisfied, satisfied, satisfied},
		{"no protected action", notObserved, notObserved, notObserved},
		{"one checked and one absent", satisfied, notObserved, inconclusive},
		{"one checked and one uncertain", satisfied, inconclusive, inconclusive},
		{"violation precedes uncertain evidence", violation, inconclusive, violation},
		{"uncertain evidence precedes violation", inconclusive, violation, violation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combinedOutcome([]ruleResult{{Outcome: tc.first}, {Outcome: tc.second}})
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAssessUsesTheRulesSuppliedForThisTrace(t *testing.T) {
	const (
		commercialRule         = "warehouse.dispatch"
		payment                = "payment.confirmed"
		dispatch               = "order.dispatched"
		alternateAuthorization = "buyer.invoice-credit-approved"
		recordedPayment        = 1
		recordedDispatch       = 2
	)
	observed := workflowObservations{
		History: completeHistory,
		Events:  []event{{Sequence: recordedPayment, Name: payment}, {Sequence: recordedDispatch, Name: dispatch}},
	}
	rules := []rule{{ID: commercialRule, Target: dispatch, Requires: []string{payment}}}
	first, err := assess(t.Context(), rules, observed)
	if err != nil || first.Outcome != satisfied {
		t.Fatalf("the supplied payment rule was not satisfied: %+v %v", first, err)
	}
	rules[0].Requires = []string{alternateAuthorization}
	second, err := assess(t.Context(), rules, observed)
	if err != nil || second.Outcome != violation {
		t.Fatalf("the replacement rule was not enforced: %+v %v", second, err)
	}
}
