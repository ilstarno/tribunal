// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"errors"
	"io"
)

var errValueComparison = errors.New("invalid or unsupported value comparison trace")

func inspectValueComparison(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	trace, err := readObservationTrace[valueComparisonTrace](ctx, in, errValueComparison)
	if err != nil {
		return FamilyObservation{}, err
	}
	if !validObservationTrace(trace.Version, trace.History, trace.Observations) {
		return FamilyObservation{}, errValueComparison
	}
	var summary observationSummary
	for _, item := range trace.Observations {
		if err := ctx.Err(); err != nil {
			return FamilyObservation{}, err
		}
		if !summary.advance(item.Sequence, trace.History) {
			return FamilyObservation{}, errValueComparison
		}
		if item.Reference == nil || item.Applied == nil {
			summary.unknown = true
			continue
		}
		if *item.Reference != *item.Applied {
			summary.contradicted = true
		}
	}
	return observation(trace.History, summary.outcome(trace.History), ctx.Err())
}
