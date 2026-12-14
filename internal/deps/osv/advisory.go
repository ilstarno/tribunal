// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

type advisory struct {
	ID        string     `json:"id"`
	Modified  string     `json:"modified"`
	Withdrawn string     `json:"withdrawn"`
	Aliases   []string   `json:"aliases"`
	Affected  []affected `json:"affected"`
}
