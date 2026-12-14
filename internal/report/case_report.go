// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

type caseReport struct {
	Version int          `json:"version"`
	Review  string       `json:"review"`
	Verdict string       `json:"verdict"`
	Cases   []caseRecord `json:"cases"`
}
