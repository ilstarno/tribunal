// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type ruleResult struct {
	ID                string  `json:"id"`
	Outcome           outcome `json:"outcome"`
	Satisfied         uint32  `json:"satisfied"`
	Violations        uint32  `json:"violations"`
	Inconclusive      uint32  `json:"inconclusive"`
	FirstViolation    uint32  `json:"first_violation_sequence,omitempty"`
	FirstInconclusive uint32  `json:"first_inconclusive_sequence,omitempty"`
}

func (r *ruleResult) record(ready bool, history history, sequence uint32) {
	if ready {
		r.Satisfied++
		return
	}
	if history == completeHistory {
		if r.Violations == 0 {
			r.FirstViolation = sequence
		}
		r.Violations++
		return
	}
	if r.Inconclusive == 0 {
		r.FirstInconclusive = sequence
	}
	r.Inconclusive++
}

func (r ruleResult) outcome() outcome {
	switch {
	case r.Violations > 0:
		return violation
	case r.Inconclusive > 0:
		return inconclusive
	case r.Satisfied > 0:
		return satisfied
	default:
		return notObserved
	}
}
