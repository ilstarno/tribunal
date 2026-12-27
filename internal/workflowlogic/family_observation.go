// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type FamilyObservation struct {
	Family  FamilyID      `json:"family"`
	Name    string        `json:"name"`
	State   evidenceState `json:"state"`
	History history       `json:"history,omitzero"`
	Outcome outcome       `json:"outcome,omitzero"`
}
