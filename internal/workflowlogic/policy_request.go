// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const firstPolicyRevision = 1

var (
	errPolicyRequest   = errors.New("invalid or unsupported workflow policy request")
	errPolicySelection = errors.New("workflow policy does not match the selected id and revision")
)

type policyRequest struct {
	Version uint32               `json:"version"`
	Policy  workflowPolicy       `json:"policy"`
	Trace   workflowObservations `json:"trace"`
}

type workflowPolicy struct {
	PolicySelection `json:",inline"`
	Rules           []rule `json:"rules"`
}

type workflowObservations struct {
	History history `json:"history"`
	Events  []event `json:"events"`
}

func readPolicyRequest(in io.Reader, selected PolicySelection) (policyRequest, error) {
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return policyRequest{}, errPolicyRequest
	}
	var input policyRequest
	if json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)) != nil ||
		input.Version != schemaVersion || !input.Policy.Valid() ||
		!validRules(input.Policy.Rules) || !validHistory(input.Trace.History) ||
		!validEvents(input.Trace.Events, input.Trace.History) {
		return policyRequest{}, errPolicyRequest
	}
	if input.Policy.PolicySelection != selected {
		return policyRequest{}, errPolicySelection
	}
	return input, nil
}
