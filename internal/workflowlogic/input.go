// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/platform"
	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	schemaVersion   = 1
	maxInputBytes   = 256 << 10
	maxDepth        = 8
	maxRules        = 64
	maxRequirements = 8
	maxEvents       = 2048
	firstSequence   = 1
)

var errTrace = errors.New("invalid or unsupported workflow trace")

func readTrace(in io.Reader) (trace, error) {
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return trace{}, errTrace
	}
	var input trace
	if json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)) != nil ||
		input.Version != schemaVersion ||
		!validHistory(input.History) ||
		!validRules(input.Rules) || !validEvents(input.Events, input.History) {
		return trace{}, errTrace
	}
	return input, nil
}

func validHistory(value history) bool {
	return value == completeHistory || value == partialHistory
}

func validRules(rules []rule) bool {
	if len(rules) == 0 || len(rules) > maxRules {
		return false
	}
	identifiers := make(map[string]struct{}, len(rules))
	for _, item := range rules {
		if !platform.ValidRule(item.ID) || !platform.ValidRule(item.Target) ||
			len(item.Requires) == 0 || len(item.Requires) > maxRequirements {
			return false
		}
		if !addUnique(identifiers, item.ID) {
			return false
		}
		names := make(map[string]struct{}, len(item.Requires))
		for _, name := range item.Requires {
			if name == item.Target || !platform.ValidRule(name) || !addUnique(names, name) {
				return false
			}
		}
	}
	return true
}

func addUnique(set map[string]struct{}, value string) bool {
	if _, exists := set[value]; exists {
		return false
	}
	set[value] = struct{}{}
	return true
}

func validEvents(events []event, history history) bool {
	if events == nil || len(events) > maxEvents {
		return false
	}
	var previous uint32
	for _, item := range events {
		if !validSequence(previous, item.Sequence, history) || !platform.ValidRule(item.Name) {
			return false
		}
		previous = item.Sequence
	}
	return true
}

func validSequence(previous, current uint32, history history) bool {
	return current > previous && (history != completeHistory || current == previous+firstSequence)
}
