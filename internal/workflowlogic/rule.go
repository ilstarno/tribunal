// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type rule struct {
	ID       string   `json:"id"`
	Target   string   `json:"target"`
	Requires []string `json:"requires"`
}
