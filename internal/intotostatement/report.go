// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

const (
	reportVersion = 1
	reportProfile = "in-toto-statement-v1-sha256"
	structureOnly = "structure-only"
)

type report struct {
	Version      int    `json:"version"`
	Profile      string `json:"profile"`
	SubjectCount int    `json:"subject_count"`
	Assessment   string `json:"assessment"`
}
