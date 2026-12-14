// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "uuid"

type response struct {
	Version         int        `json:"version"`
	Kind            frame      `json:"kind"`
	Case            uuid.UUID  `json:"case"`
	Assessment      assessment `json:"assessment"`
	Explanation     string     `json:"explanation"`
	ProposedChange  string     `json:"proposed_change"`
	RegressionCheck string     `json:"regression_check"`
}
