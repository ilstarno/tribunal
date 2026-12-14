// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "uuid"

type request struct {
	Version      int       `json:"version"`
	Kind         frame     `json:"kind"`
	Case         uuid.UUID `json:"case"`
	Finding      Finding   `json:"finding"`
	Instructions string    `json:"instructions"`
}
