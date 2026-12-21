// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type event struct {
	Sequence uint32 `json:"sequence"`
	Name     string `json:"event"`
}
