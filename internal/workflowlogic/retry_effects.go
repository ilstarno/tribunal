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

const retryEffectsRule = "at-most-one-committed-effect"

var errRetryEffects = errors.New("invalid or unsupported retry effect observations")

func CheckRetryEffects(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return errRetryEffects
	}
	var input retryEffectsInput
	if json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)) != nil ||
		input.Version != schemaVersion || !validHistory(input.History) ||
		input.Receipts == nil || len(input.Receipts) > maxEvents {
		return errRetryEffects
	}
	result, err := assessRetryEffects(ctx, input)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, result)
}

func assessRetryEffects(ctx context.Context, input retryEffectsInput) (retryEffectsReport, error) {
	result := retryEffectsReport{
		Version: schemaVersion, Evidence: evidenceKind, History: input.History,
		Rule: retryEffectsRule, Observations: len(input.Receipts),
	}
	seen := make(map[string]struct{}, len(input.Receipts))
	for index, receipt := range input.Receipts {
		if err := ctx.Err(); err != nil {
			return retryEffectsReport{}, err
		}
		if !platform.ValidRule(receipt) {
			return retryEffectsReport{}, errRetryEffects
		}
		if !addUnique(seen, receipt) {
			result.RepeatedObservations++
			continue
		}
		result.DistinctEffects++
		if result.DistinctEffects == secondDistinctEffect {
			result.FirstViolationObservation = index + 1
		}
	}
	result.Outcome = result.verdict()
	return result, nil
}
