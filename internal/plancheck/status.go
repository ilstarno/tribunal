// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

type status string

const (
	indeterminate status = "indeterminate"
	satisfied     status = "satisfied"
	violation     status = "violation"
)
