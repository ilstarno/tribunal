// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"encoding/json/v2"
	"io"
)

func WriteCoverage(ctx context.Context, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, summarizeCoverage(workflowFamilies()))
}

func workflowFamilies() []familyCoverage {
	return []familyCoverage{
		{ID: "BL-01", Name: "Verified actor", Status: notImplemented},
		{ID: "BL-02", Name: "Object and tenant scope", Status: notImplemented},
		{ID: "BL-03", Name: "Delegated authority", Status: notImplemented},
		{ID: "BL-04", Name: "Ordered prerequisites", Status: traceCheck,
			Command: "check-workflow", Evidence: evidenceKind, Example: "examples/workflow-trace.json"},
		{ID: "BL-05", Name: "Separation of duties", Status: traceCheck,
			Command: "check-approval-independence", Evidence: evidenceKind, Example: "examples/approval-trace.json"},
		{ID: "BL-06", Name: "Authoritative business values", Status: notImplemented},
		{ID: "BL-07", Name: "Committed effects across retries", Status: traceCheck,
			Command: "check-retry-effects", Evidence: evidenceKind, Example: "examples/retry-effects-trace.json"},
		{ID: "BL-08", Name: "Concurrent allocation limits", Status: traceCheck,
			Command: "check-allocation-capacity", Evidence: evidenceKind, Example: "examples/capacity-trace.json"},
		{ID: "BL-09", Name: "Partial failure and reconciliation", Status: traceCheck,
			Command: "check-failure-recovery", Evidence: evidenceKind, Example: "examples/recovery-trace.json"},
		{ID: "BL-10", Name: "Cancellation, expiry, and revocation", Status: traceCheck,
			Command: "check-cancellation-cutoff", Evidence: evidenceKind, Example: "examples/cancellation-trace.json"},
		{ID: "BL-11", Name: "Business value constraints", Status: notImplemented},
		{ID: "BL-12", Name: "Data and instruction boundaries", Status: notImplemented},
		{ID: "BL-13", Name: "Approved information destinations", Status: notImplemented},
		{ID: "BL-14", Name: "Effective access and routing", Status: notImplemented},
		{ID: "BL-15", Name: "Limits under load and failure", Status: notImplemented},
		{ID: "BL-16", Name: "Decision evidence completeness", Status: notImplemented},
		{ID: "BL-17", Name: "Revision-bound release evidence", Status: notImplemented},
	}
}
