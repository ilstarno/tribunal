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

var errCancellationTrace = errors.New("invalid or unsupported cancellation trace")

func CheckCancellationCutoff(ctx context.Context, in io.Reader, out io.Writer) error {
	result, err := inspectCancellation(ctx, in)
	return writeResult(ctx, out, result, err)
}

func inspectCancellation(ctx context.Context, in io.Reader) (cancellationReport, error) {
	if err := ctx.Err(); err != nil {
		return cancellationReport{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return cancellationReport{}, errCancellationTrace
	}
	var trace cancellationTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Events == nil || len(trace.Events) > maxEvents {
		return cancellationReport{}, errCancellationTrace
	}
	report := cancellationReport{
		Version: schemaVersion, Evidence: evidenceKind, History: trace.History, Rule: cancellationRule,
	}
	var previous uint32
	for _, item := range trace.Events {
		if err := ctx.Err(); err != nil {
			return cancellationReport{}, err
		}
		if !validSequence(previous, item.Sequence, trace.History) || !report.observe(item) {
			return cancellationReport{}, errCancellationTrace
		}
		previous = item.Sequence
	}
	if err := ctx.Err(); err != nil {
		return cancellationReport{}, err
	}
	report.Outcome = report.verdict()
	return report, nil
}
