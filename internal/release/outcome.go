// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

type Outcome uint8

const (
	OutcomeUnset Outcome = iota
	HoldForEvidence
	HoldForFix
	Pass
)
