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
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return errCancellationTrace
	}
	var trace cancellationTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Events == nil || len(trace.Events) > maxEvents {
		return errCancellationTrace
	}
	report := cancellationReport{
		Version: schemaVersion, Evidence: evidenceKind, History: trace.History, Rule: cancellationRule,
	}
	var previous uint32
	for _, item := range trace.Events {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validSequence(previous, item.Sequence, trace.History) || !report.observe(item) {
			return errCancellationTrace
		}
		previous = item.Sequence
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	report.Outcome = report.verdict()
	return json.MarshalWrite(out, report)
}
