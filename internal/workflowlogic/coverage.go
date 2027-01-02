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
		{ID: verifiedActor, Name: "Verified actor", Status: notImplemented},
		{ID: objectScope, Name: "Object and tenant scope", Status: notImplemented},
		{ID: delegatedAuthority, Name: "Delegated authority", Status: notImplemented},
		{ID: orderedPrerequisites, Name: "Ordered prerequisites", Status: traceCheck,
			Command: CheckWorkflowCommand, Evidence: evidenceKind, Example: "examples/workflow-trace.json"},
		{ID: approvalIndependence, Name: "Separation of duties", Status: traceCheck,
			Command: CheckApprovalIndependenceCommand, Evidence: evidenceKind, Example: "examples/approval-trace.json"},
		{ID: authoritativeValues, Name: "Authoritative business values", Status: traceCheck,
			Command: ReviewLogicCommand, Evidence: evidenceKind, Example: "examples/value-comparison-review.json"},
		{ID: retryEffects, Name: "Committed effects across retries", Status: traceCheck,
			Command: CheckRetryEffectsCommand, Evidence: evidenceKind, Example: "examples/retry-effects-trace.json"},
		{ID: allocationCapacity, Name: "Concurrent allocation limits", Status: traceCheck,
			Command: CheckAllocationCapacityCommand, Evidence: evidenceKind, Example: "examples/capacity-trace.json"},
		{ID: failureRecovery, Name: "Partial failure and reconciliation", Status: traceCheck,
			Command: CheckFailureRecoveryCommand, Evidence: evidenceKind, Example: "examples/recovery-trace.json"},
		{ID: cancellationCutoff, Name: "Cancellation, expiry, and revocation", Status: traceCheck,
			Command: CheckCancellationCutoffCommand, Evidence: evidenceKind, Example: "examples/cancellation-trace.json"},
		{ID: businessConstraints, Name: "Business value constraints", Status: traceCheck,
			Command: ReviewLogicCommand, Evidence: evidenceKind, Example: "examples/business-value-review.json"},
		{ID: instructionBoundaries, Name: "Data and instruction boundaries", Status: notImplemented},
		{ID: approvedDestinations, Name: "Approved information destinations", Status: notImplemented},
		{ID: effectiveConfiguration, Name: "Effective access and routing", Status: notImplemented},
		{ID: loadLimits, Name: "Limits under load and failure", Status: traceCheck,
			Command: ReviewLogicCommand, Evidence: evidenceKind, Example: "examples/load-limit-review.json"},
		{ID: decisionEvidence, Name: "Decision evidence completeness", Status: traceCheck,
			Command: ReviewLogicCommand, Evidence: evidenceKind, Example: "examples/decision-evidence-review.json"},
		{ID: releaseEvidence, Name: "Revision-bound release evidence", Status: notImplemented},
	}
}
