// Project: Tribunal contributors
// Author: Indrit Zeqiri

package slsaprovenance

const (
	reportVersion = 1
	reportProfile = "slsa-build-provenance-v1-sha256"
	structureOnly = "structure-only"
)

type report struct {
	Version      int    `json:"version"`
	Profile      string `json:"profile"`
	SubjectCount int    `json:"subject_count"`
	Assessment   string `json:"assessment"`
}
