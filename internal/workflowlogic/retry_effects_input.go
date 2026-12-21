// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type retryEffectsInput struct {
	Version  uint32   `json:"version"`
	History  history  `json:"history"`
	Receipts []string `json:"committed_receipts"`
}
