// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/platform"
	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

var errApprovalTrace = errors.New("invalid or unsupported approval trace")

func CheckApprovalIndependence(ctx context.Context, in io.Reader, out io.Writer) error {
	result, err := inspectApproval(ctx, in)
	return writeResult(ctx, out, result, err)
}

func inspectApproval(ctx context.Context, in io.Reader) (approvalReport, error) {
	if err := ctx.Err(); err != nil {
		return approvalReport{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return approvalReport{}, errApprovalTrace
	}
	var input approvalTrace
	if json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)) != nil ||
		input.Version != schemaVersion || !validHistory(input.History) ||
		input.Events == nil || len(input.Events) > maxEvents {
		return approvalReport{}, errApprovalTrace
	}
	result, err := assessApprovalIndependence(ctx, input)
	if err != nil {
		return approvalReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return approvalReport{}, err
	}
	return result, nil
}

func assessApprovalIndependence(ctx context.Context, input approvalTrace) (approvalReport, error) {
	result := approvalReport{
		Version: schemaVersion, Evidence: evidenceKind, History: input.History, Rule: approvalIndependenceRule,
	}
	var previous uint32
	var requester *string
	var seenRequest bool
	for _, item := range input.Events {
		if err := ctx.Err(); err != nil {
			return approvalReport{}, err
		}
		if !validSequence(previous, item.Sequence, input.History) ||
			(item.Actor != nil && !platform.ValidRule(*item.Actor)) {
			return approvalReport{}, errApprovalTrace
		}
		previous = item.Sequence
		switch item.Kind {
		case approvalRequested:
			if seenRequest {
				return approvalReport{}, errApprovalTrace
			}
			seenRequest, requester = true, item.Actor
		case approvalGranted:
			result.observe(item, requester)
		default:
			return approvalReport{}, errApprovalTrace
		}
	}
	result.Outcome = result.verdict()
	return result, nil
}
