// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/sqlsyntax"
)

type sqlRequest struct {
	Version             int              `json:"version"`
	Kind                frame            `json:"kind"`
	Case                uuid.UUID        `json:"case"`
	Observation         sqlsyntax.Report `json:"observation"`
	Allowed             []sqlAssessment  `json:"allowed_assessments"`
	ResponseKind        frame            `json:"response_kind"`
	MaxExplanationBytes int              `json:"max_explanation_bytes"`
	Instructions        string           `json:"instructions"`
}
