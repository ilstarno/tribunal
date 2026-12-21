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

var errRecoveryTrace = errors.New("invalid or unsupported recovery trace")

func CheckFailureRecovery(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return errRecoveryTrace
	}
	var trace recoveryTrace
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil ||
		trace.Version != schemaVersion || !validHistory(trace.History) ||
		trace.Events == nil || len(trace.Events) > maxEvents {
		return errRecoveryTrace
	}
	report := recoveryReport{
		Version: schemaVersion, Evidence: evidenceKind, History: trace.History, Rule: recoveryRule, Outcome: notObserved,
	}
	var previous uint32
	for _, item := range trace.Events {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validSequence(previous, item.Sequence, trace.History) || !report.observe(item) {
			return errRecoveryTrace
		}
		previous = item.Sequence
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(trace.Events) != 0 {
		report.Outcome = report.verdict()
	}
	return json.MarshalWrite(out, report)
}
