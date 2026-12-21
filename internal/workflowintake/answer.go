// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

type answer struct {
	Question questionID  `json:"question"`
	State    answerState `json:"state"`
	Choices  choices     `json:"choices,omitempty"`
}
