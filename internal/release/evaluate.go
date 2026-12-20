// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import (
	"cmp"
	"slices"
	"time"
)

const (
	maxChecks   = 128
	maxReceipts = 256
)

func Evaluate(in Input) Decision {
	decision := Decision{Outcome: HoldForEvidence}
	required, valid := checksFor(in)
	if !valid {
		decision.Reasons = []Reason{{Code: InvalidInput}}
		return decision
	}

	decision.Outcome = Pass
	counts := make(map[string]int, len(required))
	for _, receipt := range in.Receipts {
		check, found := required[receipt.Check.Name]
		if !found {
			decision.record(Reason{Code: UnexpectedReceipt})
			continue
		}
		counts[check.Name]++
		if code := assess(in, check, receipt); code != NoReason {
			decision.record(Reason{Check: check.Name, Code: code})
		}
	}

	for name := range required {
		switch {
		case counts[name] == 0:
			decision.record(Reason{Check: name, Code: MissingReceipt})
		case counts[name] > 1:
			decision.record(Reason{Check: name, Code: DuplicateReceipt})
		}
	}

	slices.SortFunc(decision.Reasons, func(a, b Reason) int {
		return cmp.Or(cmp.Compare(a.Check, b.Check), cmp.Compare(a.Code, b.Code))
	})
	decision.Reasons = slices.Compact(decision.Reasons)
	return decision
}

func checksFor(in Input) (map[string]Check, bool) {
	if !in.Subject.valid() || in.At.IsZero() || in.Policy.Revision == "" ||
		in.Policy.MaxAge <= 0 || len(in.Policy.Required) == 0 ||
		len(in.Policy.Required) > maxChecks || len(in.Receipts) > maxReceipts {
		return nil, false
	}
	required := make(map[string]Check, len(in.Policy.Required))
	for _, check := range in.Policy.Required {
		if check.Name == "" || check.Scope == "" || check.Producer == "" {
			return nil, false
		}
		if _, duplicate := required[check.Name]; duplicate {
			return nil, false
		}
		required[check.Name] = check
	}
	return required, true
}

func assess(in Input, check Check, receipt Receipt) ReasonCode {
	if receipt.Subject != in.Subject || receipt.PolicyRevision != in.Policy.Revision ||
		receipt.Check != check {
		return MisboundReceipt
	}
	if !fresh(in.At, receipt.ObservedAt, in.Policy.MaxAge) {
		return UnfreshReceipt
	}
	switch receipt.State {
	case EvidenceSatisfied:
		return NoReason
	case EvidenceDefect:
		return ConfirmedDefect
	default:
		return IndeterminateReceipt
	}
}

func (d *Decision) record(reason Reason) {
	d.Reasons = append(d.Reasons, reason)
	if reason.Code == ConfirmedDefect {
		d.Outcome = HoldForFix
	} else if d.Outcome == Pass {
		d.Outcome = HoldForEvidence
	}
}

func fresh(at, observedAt time.Time, maxAge time.Duration) bool {
	age := at.Sub(observedAt)
	return !observedAt.IsZero() && age >= 0 && age < maxAge
}
