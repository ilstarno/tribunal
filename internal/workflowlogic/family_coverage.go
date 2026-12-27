// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type familyCoverage struct {
	ID       FamilyID       `json:"id"`
	Name     string         `json:"name"`
	Status   coverageStatus `json:"status"`
	Command  Command        `json:"command,omitzero"`
	Evidence evidenceSource `json:"evidence,omitzero"`
	Example  string         `json:"example,omitzero"`
}
