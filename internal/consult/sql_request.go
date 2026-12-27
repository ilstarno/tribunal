// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/sqlsyntax"
)

const (
	sqlRequestFrame frame = "sql-review-request"
	sqlInstructions       = "Explain the supplied generic SQL grammar observation only. Recovery may mean unsupported dialect or malformed syntax. Choose one of allowed_assessments. Return one sql-review-proposal JSON frame with the same version and case, assessment, and explanation. Do not infer database execution, source content, or a security verdict. Do not send commands, patches, or tool calls."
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
