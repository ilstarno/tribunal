// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const capacityRule = "allocated-units-within-limit"

type capacityReport struct {
	Version                uint32         `json:"version"`
	Evidence               evidenceSource `json:"evidence"`
	History                history        `json:"history"`
	Rule                   string         `json:"rule"`
	MaxUnits               uint64         `json:"max_units,string"`
	Observations           int            `json:"observations"`
	UnknownObservations    int            `json:"unknown_observations"`
	OverLimitObservations  int            `json:"over_limit_observations"`
	FirstViolationSequence uint32         `json:"first_violation_sequence,omitzero"`
	Outcome                outcome        `json:"outcome"`
}

func (r capacityReport) verdict() outcome {
	switch {
	case r.OverLimitObservations > 0:
		return violation
	case r.Observations == 0:
		return notObserved
	case r.History == partialHistory || r.UnknownObservations != 0:
		return inconclusive
	default:
		return satisfied
	}
}

func (r *capacityReport) observe(item capacityObservation) {
	if item.UsedUnits == nil {
		r.UnknownObservations++
		return
	}
	if *item.UsedUnits <= r.MaxUnits {
		return
	}
	if r.OverLimitObservations == 0 {
		r.FirstViolationSequence = item.Sequence
	}
	r.OverLimitObservations++
}
