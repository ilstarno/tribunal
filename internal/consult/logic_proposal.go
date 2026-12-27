// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"slices"
	"uuid"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const logicProposalFrame frame = "logic-review-proposal"

type logicProposal struct {
	Version     int                      `json:"version"`
	Kind        frame                    `json:"kind"`
	Case        uuid.UUID                `json:"case"`
	Priorities  []workflowlogic.FamilyID `json:"priorities"`
	Explanation string                   `json:"explanation"`
}

func (p logicProposal) valid(request logicRequest) bool {
	if p.Version != request.Version || p.Kind != logicProposalFrame || p.Case != request.Case ||
		p.Priorities == nil || len(p.Priorities) > len(request.Allowed) ||
		(len(p.Priorities) == 0 && len(request.Allowed) != 0) || !validText(p.Explanation, true) {
		return false
	}
	seen := make(map[workflowlogic.FamilyID]struct{}, len(p.Priorities))
	for _, id := range p.Priorities {
		if _, duplicate := seen[id]; duplicate || !slices.Contains(request.Allowed, id) {
			return false
		}
		seen[id] = struct{}{}
	}
	for _, required := range request.Required {
		if _, exists := seen[required]; !exists {
			return false
		}
	}
	return true
}
