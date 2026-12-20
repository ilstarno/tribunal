// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

type result struct {
	Version int    `json:"version"`
	Control string `json:"control"`
	Status  status `json:"status"`
}
