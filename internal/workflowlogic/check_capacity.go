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

var errCapacityTrace = errors.New("invalid or unsupported capacity trace")

func CheckAllocationCapacity(ctx context.Context, limit uint64, in io.Reader, out io.Writer) error {
	result, err := inspectAllocation(ctx, limit, in)
	return writeResult(ctx, out, result, err)
}

func inspectAllocation(ctx context.Context, limit uint64, in io.Reader) (capacityReport, error) {
	if err := ctx.Err(); err != nil {
		return capacityReport{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return capacityReport{}, errCapacityTrace
	}
	var trace capacityTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Observations == nil || len(trace.Observations) > maxEvents {
		return capacityReport{}, errCapacityTrace
	}
	report, err := assessCapacity(ctx, limit, trace)
	if err != nil {
		return capacityReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return capacityReport{}, err
	}
	return report, nil
}

func assessCapacity(ctx context.Context, limit uint64, trace capacityTrace) (capacityReport, error) {
	result := capacityReport{
		Version: schemaVersion, Evidence: evidenceKind, History: trace.History, Rule: capacityRule,
		MaxUnits: limit, Observations: len(trace.Observations),
	}
	var previous uint32
	for _, item := range trace.Observations {
		if err := ctx.Err(); err != nil {
			return capacityReport{}, err
		}
		if !validSequence(previous, item.Sequence, trace.History) {
			return capacityReport{}, errCapacityTrace
		}
		previous = item.Sequence
		result.observe(item)
	}
	result.Outcome = result.verdict()
	return result, nil
}
