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

var errBusinessValues = errors.New("invalid or unsupported business value trace")

func inspectBusinessValues(ctx context.Context, in io.Reader) (FamilyObservation, error) {
	if err := ctx.Err(); err != nil {
		return FamilyObservation{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return FamilyObservation{}, errBusinessValues
	}
	var trace businessValueTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Minimum == nil || trace.Maximum == nil || *trace.Minimum > *trace.Maximum ||
		trace.Observations == nil || len(trace.Observations) > maxEvents {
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
