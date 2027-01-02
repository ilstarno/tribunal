// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"errors"
	"io"
)

var errDecisionTrace = errors.New("invalid or unsupported decision evidence trace")

func inspectDecisionEvidence(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	trace, err := readObservationTrace[decisionTrace](ctx, in, errDecisionTrace)
	if err != nil {
		return FamilyObservation{}, err
	}
	if !validObservationTrace(trace.Version, trace.History, trace.Observations) {
		return FamilyObservation{}, errDecisionTrace
	}
	var summary observationSummary
	for _, item := range trace.Observations {
		if err := ctx.Err(); err != nil {
			return FamilyObservation{}, err
		}
		if !summary.advance(item.Sequence, trace.History) {
			return FamilyObservation{}, errDecisionTrace
		}
		recordDecision(&summary, item)
	}
	return observation(trace.History, summary.outcome(trace.History), ctx.Err())
}

func recordDecision(s *observationSummary, item decisionObservation) {
	for _, recorded := range [...]*bool{
		item.CorrelationRecorded, item.PolicyRecorded, item.ActorClassRecorded,
		item.OutcomeRecorded, item.StateChangeRecorded,
	} {
		if recorded == nil {
			s.unknown = true
		} else if !*recorded {
			s.contradicted = true
		}
	}
}
