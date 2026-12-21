// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

type questionID string

const (
	consequences questionID = "consequences"
	actions      questionID = "actions"
	authority    questionID = "authority"
	lifecycle    questionID = "lifecycle"
	entryPoints  questionID = "entry-points"
	evidence     questionID = "evidence"
	failureModes questionID = "failure-modes"
)
