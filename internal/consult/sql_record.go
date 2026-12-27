// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"uuid"

	"github.com/ilstarno/tribunal/internal/sqlsyntax"
)

const sqlRecordFrame frame = "sql-review-record"

type sqlRecord struct {
	Version     int              `json:"version"`
	Kind        frame            `json:"kind"`
	Case        uuid.UUID        `json:"case"`
	Status      status           `json:"status"`
	Observation sqlsyntax.Report `json:"observation"`
	Proposal    sqlResponse      `json:"proposal"`
}
