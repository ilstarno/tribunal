// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type decisionTrace struct {
	Version      uint32                `json:"version"`
	History      history               `json:"history"`
	Observations []decisionObservation `json:"observations"`
}

type decisionObservation struct {
	Sequence            uint32 `json:"sequence"`
	CorrelationRecorded *bool  `json:"correlation_recorded"`
	PolicyRecorded      *bool  `json:"policy_recorded"`
	ActorClassRecorded  *bool  `json:"actor_class_recorded"`
	OutcomeRecorded     *bool  `json:"outcome_recorded"`
	StateChangeRecorded *bool  `json:"state_change_recorded"`
}
