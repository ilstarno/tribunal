// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type trace struct {
	Version uint32  `json:"version"`
	History history `json:"history"`
	Rules   []rule  `json:"rules"`
	Events  []event `json:"events"`
}
