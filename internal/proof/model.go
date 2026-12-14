// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

type model struct {
	Roles    []string `json:"roles"`
	Actions  []string `json:"actions"`
	Required []rule   `json:"required_allow"`
	Actual   []rule   `json:"modeled_allow"`
}
