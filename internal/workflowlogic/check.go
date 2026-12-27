// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"io"
)

const evidenceKind = "supplied-trace"

func Check(ctx context.Context, in io.Reader, out io.Writer) error {
	result, err := inspectWorkflow(ctx, in)
	return writeResult(ctx, out, result, err)
}

func inspectWorkflow(ctx context.Context, in io.Reader) (report, error) {
	if err := ctx.Err(); err != nil {
		return report{}, err
	}
	input, err := readTrace(in)
	if err != nil {
		return report{}, err
	}
	result, err := assess(ctx, input.Rules, workflowObservations{History: input.History, Events: input.Events})
	if err != nil {
		return report{}, err
	}
	if err := ctx.Err(); err != nil {
		return report{}, err
	}
	return result, nil
}

func assess(ctx context.Context, rules []rule, observed workflowObservations) (report, error) {
	result := report{
		Version:  schemaVersion,
		Evidence: evidenceKind,
		History:  observed.History,
		Events:   uint32(len(observed.Events)),
		Rules:    make([]ruleResult, len(rules)),
	}
	byTarget := make(map[string][]int, len(rules))
	for index, item := range rules {
		result.Rules[index].ID = item.ID
		byTarget[item.Target] = append(byTarget[item.Target], index)
	}
	seen := make(map[string]struct{})
	for _, item := range observed.Events {
		if err := ctx.Err(); err != nil {
			return report{}, err
		}
		for _, index := range byTarget[item.Name] {
			ready := hasPrerequisites(seen, rules[index].Requires)
			result.Rules[index].record(ready, observed.History, item.Sequence)
		}
		seen[item.Name] = struct{}{}
	}
	for index := range result.Rules {
		result.Rules[index].Outcome = result.Rules[index].outcome()
	}
	result.Outcome = combinedOutcome(result.Rules)
	return result, nil
}

func hasPrerequisites(seen map[string]struct{}, required []string) bool {
	for _, name := range required {
		if _, observed := seen[name]; !observed {
			return false
		}
	}
	return true
}
