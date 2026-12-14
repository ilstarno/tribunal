// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

type scopeCoverage struct {
	Scanned     int `json:"scanned"`
	Excluded    int `json:"excluded"`
	Oversized   int `json:"oversized"`
	Symlinks    int `json:"symlinks"`
	Unsupported int `json:"unsupported"`
}
