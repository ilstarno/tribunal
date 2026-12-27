// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const (
	logicRequestFrame frame = "logic-review-request"
	logicInstructions       = "Review the supplied workflow observation matrix. Explain priorities for reviewing observed contradictions and gaps in the provided evidence. Return one logic-review-proposal frame with the same version and case, a unique ordered list of priorities selected from allowed_priorities (including every member of required_priorities), and a plain-text explanation. The traces are caller declarations, not authenticated facts or one shared execution. Do not infer source, identities, effective behavior or a release verdict. Do not send commands, patches, or tool calls."
)

type logicRequest struct {
	Version             int                        `json:"version"`
	Kind                frame                      `json:"kind"`
	Case                uuid.UUID                  `json:"case"`
	Observation         workflowlogic.BundleReport `json:"observation"`
	Allowed             []workflowlogic.FamilyID   `json:"allowed_priorities"`
	Required            []workflowlogic.FamilyID   `json:"required_priorities"`
	ResponseKind        frame                      `json:"response_kind"`
	MaxExplanationBytes int                        `json:"max_explanation_bytes"`
	Instructions        string                     `json:"instructions"`
}
