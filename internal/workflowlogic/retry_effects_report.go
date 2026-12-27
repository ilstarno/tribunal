// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const (
	noEffects            = 0
	secondDistinctEffect = 2
)

type retryEffectsReport struct {
	Version                   uint32         `json:"version"`
	Evidence                  evidenceSource `json:"evidence"`
	History                   history        `json:"history"`
	Rule                      string         `json:"rule"`
	Observations              int            `json:"observations"`
	DistinctEffects           int            `json:"distinct_effects"`
	RepeatedObservations      int            `json:"repeated_observations"`
	FirstViolationObservation int            `json:"first_violation_observation,omitzero"`
	Outcome                   outcome        `json:"outcome"`
}

func (r retryEffectsReport) verdict() outcome {
	switch {
	case r.DistinctEffects >= secondDistinctEffect:
		return violation
	case r.DistinctEffects == noEffects:
		return notObserved
	case r.History == partialHistory:
		return inconclusive
	default:
		return satisfied
	}
}
