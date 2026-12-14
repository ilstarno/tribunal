// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

type certificate struct {
	ModelSHA256 string     `json:"model_sha256"`
	Version     int        `json:"version"`
	Property    string     `json:"property"`
	Status      string     `json:"status"`
	Checked     int        `json:"checked"`
	Mismatches  []decision `json:"mismatches"`
}
