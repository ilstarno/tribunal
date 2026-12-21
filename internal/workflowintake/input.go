// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

import (
	"encoding/json/v2"
	"errors"
	"io"
	"slices"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	schemaVersion = 1
	maxInputBytes = 16 << 10
	maxDepth      = 6
)

var errInput = errors.New("invalid or unsupported workflow intake")

type input struct {
	Version uint32   `json:"version"`
	Answers []answer `json:"answers"`
}

func readAnswers(in io.Reader, catalog []question) (map[questionID]answerState, error) {
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return nil, errInput
	}
	var value input
	if json.Unmarshal(raw, &value, json.RejectUnknownMembers(true)) != nil ||
		value.Version != schemaVersion || value.Answers == nil || len(value.Answers) > len(catalog) {
		return nil, errInput
	}
	lookup := make(map[questionID]question, len(catalog))
	for _, field := range catalog {
		lookup[field.ID] = field
	}
	answers := make(map[questionID]answerState, len(value.Answers))
	for _, item := range value.Answers {
		field, ok := lookup[item.Question]
		if _, duplicate := answers[item.Question]; !ok || duplicate || !validAnswer(item, field) {
			return nil, errInput
		}
		answers[item.Question] = item.State
	}
	return answers, nil
}

func validAnswer(item answer, field question) bool {
	switch item.State {
	case unknown:
		return len(item.Choices) == 0
	case notApplicable:
		return field.AllowNotApplicable && len(item.Choices) == 0
	case selected:
		if len(item.Choices) == 0 || len(item.Choices) > len(field.Options) {
			return false
		}
		seen := make(map[string]struct{}, len(item.Choices))
		for _, choice := range item.Choices {
			if _, duplicate := seen[choice]; duplicate || !slices.Contains(field.Options, choice) {
				return false
			}
			seen[choice] = struct{}{}
		}
		return true
	default:
		return false
	}
}
