// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

type decision struct {
	Role     string       `json:"role"`
	Action   string       `json:"action"`
	Relation relationship `json:"relation"`
	Expected bool         `json:"expected_allow"`
	Modeled  bool         `json:"modeled_allow"`
}
