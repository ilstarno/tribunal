// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type outcome string

const (
	satisfied    outcome = "satisfied-in-trace"
	violation    outcome = "violation"
	inconclusive outcome = "inconclusive"
	notObserved  outcome = "not-observed"
)
