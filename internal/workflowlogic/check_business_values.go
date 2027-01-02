// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"errors"
	"io"
)

var errBusinessValues = errors.New("invalid or unsupported business value trace")

func inspectBusinessValues(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	trace, err := readObservationTrace[businessValueTrace](ctx, in, errBusinessValues)
	if err != nil {
		return FamilyObservation{}, err
	}
	if !validObservationTrace(trace.Version, trace.History, trace.Observations) ||
		trace.Minimum == nil || trace.Maximum == nil || *trace.Minimum > *trace.Maximum {
		return FamilyObservation{}, errBusinessValues
	}
	var summary observationSummary
	for _, item := range trace.Observations {
		if err := ctx.Err(); err != nil {
			return FamilyObservation{}, err
		}
		if !summary.advance(item.Sequence, trace.History) {
			return FamilyObservation{}, errBusinessValues
		}
		if item.Value == nil {
			summary.unknown = true
			continue
		}
		if *item.Value < *trace.Minimum || *item.Value > *trace.Maximum {
			summary.contradicted = true
		}
	}
	return observation(trace.History, summary.outcome(trace.History), ctx.Err())
}
