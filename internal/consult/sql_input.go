// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

type sqlInput struct {
	Version int     `json:"version"`
	Kind    frame   `json:"kind"`
	Source  *string `json:"source"`
}
