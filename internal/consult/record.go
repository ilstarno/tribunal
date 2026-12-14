// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "uuid"

type record struct {
	Version  int       `json:"version"`
	Kind     frame     `json:"kind"`
	Case     uuid.UUID `json:"case"`
	Status   status    `json:"status"`
	Finding  Finding   `json:"finding"`
	Proposal response  `json:"proposal"`
}
