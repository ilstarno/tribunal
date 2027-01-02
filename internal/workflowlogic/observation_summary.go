// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type observationSummary struct {
	previous     uint32
	observed     bool
	unknown      bool
	contradicted bool
}

func (s *observationSummary) advance(sequence uint32, retained history) bool {
	if !validSequence(s.previous, sequence, retained) {
		return false
	}
	s.previous = sequence
	s.observed = true
	return true
}

func (s observationSummary) outcome(retained history) outcome {
	switch {
	case s.contradicted:
		return violation
	case !s.observed:
		return notObserved
	case s.unknown || retained == partialHistory:
		return inconclusive
	default:
		return satisfied
	}
}

func (s *observationSummary) recordLimit(value *uint64, limit uint64) {
	if value == nil {
		s.unknown = true
	} else if *value > limit {
		s.contradicted = true
	}
}
