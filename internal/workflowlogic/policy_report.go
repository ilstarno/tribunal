// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type policyReport struct {
	Version    uint32          `json:"version"`
	Policy     PolicySelection `json:"policy"`
	Assessment report          `json:"assessment"`
}
