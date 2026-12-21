// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type approvalTrace struct {
	Version uint32                `json:"version"`
	History history               `json:"history"`
	Events  []approvalObservation `json:"events"`
}
