// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

const scopeReportVersion = 1

type scopeReport struct {
	Version  int           `json:"version"`
	Coverage scopeCoverage `json:"coverage"`
	Findings []finding     `json:"findings"`
}
