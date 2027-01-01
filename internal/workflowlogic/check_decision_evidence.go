// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

var errDecisionTrace = errors.New("invalid or unsupported decision evidence trace")

func inspectDecisionEvidence(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	if err := ctx.Err(); err != nil {
		return FamilyObservation{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return FamilyObservation{}, errDecisionTrace
	}
	var trace decisionTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Observations == nil || len(trace.Observations) > maxEvents {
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
