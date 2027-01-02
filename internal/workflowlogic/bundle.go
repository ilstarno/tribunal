// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"strconv"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	capacityLimitBase = 10
	capacityLimitBits = 64
	maxCapacityDigits = 20
)

var errBundle = errors.New("invalid or unsupported workflow evidence bundle")

func WriteBundle(ctx context.Context, in io.Reader, out io.Writer) error {
	result, err := InspectBundle(ctx, in)
	return writeResult(ctx, out, result, err)
}

func InspectBundle(ctx context.Context, in io.Reader) (BundleReport, error) {
	if err := ctx.Err(); err != nil {
		return BundleReport{}, err
	}
	raw, ok := snapshotjson.Read(in, MaxBundleBytes, bundleDepth)
	if !ok {
		return BundleReport{}, errBundle
	}
	var input bundleInput
	if err := json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)); err != nil ||
		input.Version != schemaVersion || input.Cases == nil || len(input.Cases) > maxBundleCases {
		return BundleReport{}, errBundle
	}
	selected := make(map[FamilyID]FamilyObservation, len(input.Cases))
	for _, entry := range input.Cases {
		if err := ctx.Err(); err != nil {
			return BundleReport{}, err
		}
		if _, duplicate := selected[entry.Family]; duplicate || entry.Trace.Kind() != jsontext.KindBeginObject ||
			len(entry.Trace) > maxInputBytes || (entry.MaxUnits != nil) != (entry.Family == allocationCapacity) {
			return BundleReport{}, errBundle
		}
		result, err := evaluateFamily(ctx, entry)
		if err != nil {
			return BundleReport{}, err
		}
		selected[entry.Family] = result
	}
	if err := ctx.Err(); err != nil {
		return BundleReport{}, err
	}
	return summarizeBundle(selected), nil
}

func evaluateFamily(ctx context.Context, entry bundleCase) (FamilyObservation, error) {
	in := bytes.NewReader(entry.Trace)
	switch entry.Family {
	case orderedPrerequisites:
		result, err := inspectWorkflow(ctx, in)
		return observation(result.History, result.Outcome, err)
	case approvalIndependence:
		result, err := inspectApproval(ctx, in)
		return observation(result.History, result.Outcome, err)
	case retryEffects:
		result, err := inspectRetries(ctx, in)
		return observation(result.History, result.Outcome, err)
	case allocationCapacity:
		rawLimit, ok := snapshotjson.String(entry.MaxUnits)
		if !ok || len(rawLimit) > maxCapacityDigits {
			return FamilyObservation{}, errBundle
		}
		limit, err := strconv.ParseUint(rawLimit, capacityLimitBase, capacityLimitBits)
		if err != nil {
			return FamilyObservation{}, errBundle
		}
		result, err := inspectAllocation(ctx, limit, in)
		return observation(result.History, result.Outcome, err)
	case failureRecovery:
		result, err := inspectRecovery(ctx, in)
		return observation(result.History, result.Outcome, err)
	case authoritativeValues:
		return inspectValueComparison(ctx, in)
	case loadLimits:
		return inspectLoadLimits(ctx, in)
	case businessConstraints:
		return inspectBusinessValues(ctx, in)
	case decisionEvidence:
		return inspectDecisionEvidence(ctx, in)
	case cancellationCutoff:
		result, err := inspectCancellation(ctx, in)
		return observation(result.History, result.Outcome, err)
	default:
		return FamilyObservation{}, errBundle
	}
}

func observation(history history, outcome outcome, err error) (FamilyObservation, error) {
	if err != nil {
		return FamilyObservation{}, err
	}
	return FamilyObservation{State: evaluated, History: history, Outcome: outcome}, nil
}

func summarizeBundle(selected map[FamilyID]FamilyObservation) BundleReport {
	result := BundleReport{Version: schemaVersion, Evidence: bundleEvidence}
	for _, family := range workflowFamilies() {
		row, found := selected[family.ID]
		row.Family, row.Name = family.ID, family.Name
		switch {
		case found:
			result.Evaluated++
		case family.Status == traceCheck:
			row.State = notSupplied
			result.NotSupplied++
		default:
			row.State = noEvaluator
			result.NotImplemented++
		}
		result.Families = append(result.Families, row)
	}
	return result
}
