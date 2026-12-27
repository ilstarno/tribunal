// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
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
