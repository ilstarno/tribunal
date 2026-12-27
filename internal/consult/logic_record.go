// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const logicRecordFrame frame = "logic-review-record"

type logicRecord struct {
	Version     int                        `json:"version"`
	Kind        frame                      `json:"kind"`
	Case        uuid.UUID                  `json:"case"`
	Status      status                     `json:"status"`
	Observation workflowlogic.BundleReport `json:"observation"`
	Proposal    logicProposal              `json:"proposal"`
}
