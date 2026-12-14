// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

type rule struct {
	Role     string       `json:"role"`
	Action   string       `json:"action"`
	Relation relationship `json:"relation"`
}
