// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "uuid"

const sqlResponseFrame frame = "sql-review-proposal"

type sqlResponse struct {
	Version     int           `json:"version"`
	Kind        frame         `json:"kind"`
	Case        uuid.UUID     `json:"case"`
	Assessment  sqlAssessment `json:"assessment"`
	Explanation string        `json:"explanation"`
}
