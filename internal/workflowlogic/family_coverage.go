// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type familyCoverage struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Status   coverageStatus `json:"status"`
	Command  string         `json:"command,omitzero"`
	Evidence string         `json:"evidence,omitzero"`
	Example  string         `json:"example,omitzero"`
}
