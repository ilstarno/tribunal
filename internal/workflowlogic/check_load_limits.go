// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"errors"
	"io"
)

var errLoadLimits = errors.New("invalid or unsupported load limit trace")

func inspectLoadLimits(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	trace, err := readObservationTrace[loadLimitTrace](ctx, in, errLoadLimits)
	if err != nil {
		return FamilyObservation{}, err
	}
	if !validObservationTrace(trace.Version, trace.History, trace.Observations) ||
		trace.MaxQueueDepth == nil || trace.MaxWaitMillis == nil {
		return FamilyObservation{}, errLoadLimits
	}
	var summary observationSummary
	for _, item := range trace.Observations {
		if err := ctx.Err(); err != nil {
			return FamilyObservation{}, err
		}
		if !summary.advance(item.Sequence, trace.History) {
			return FamilyObservation{}, errLoadLimits
		}
		summary.recordLimit(item.QueueDepth, *trace.MaxQueueDepth)
		summary.recordLimit(item.WaitMillis, *trace.MaxWaitMillis)
	}
	return observation(trace.History, summary.outcome(trace.History), ctx.Err())
}
