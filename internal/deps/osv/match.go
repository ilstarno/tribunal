// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

type match struct {
	ID      string       `json:"id"`
	Aliases []string     `json:"aliases"`
	Basis   []matchBasis `json:"basis,omitempty"`
}
