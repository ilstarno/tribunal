// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const (
	evaluated   evidenceState = "evaluated"
	notSupplied evidenceState = "not-supplied"
	noEvaluator evidenceState = "not-implemented"
)

type evidenceState string
