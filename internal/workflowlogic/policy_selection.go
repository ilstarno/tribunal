// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import "github.com/ilstarno/tribunal/internal/platform"

type PolicySelection struct {
	ID       string `json:"id"`
	Revision uint32 `json:"revision"`
}

func (s PolicySelection) Valid() bool {
	return platform.ValidRule(s.ID) && s.Revision >= firstPolicyRevision
}
