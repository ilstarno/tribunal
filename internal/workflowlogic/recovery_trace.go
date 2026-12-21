// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type recoveryEvent string

const (
	recoveryFailed   recoveryEvent = "failed"
	recoveryRestored recoveryEvent = "consistency-restored"
	recoveryHandoff  recoveryEvent = "reconciliation-handoff-accepted"
	recoveryClosed   recoveryEvent = "closed"
)

type recoveryObservation struct {
	Sequence uint32        `json:"sequence"`
	Event    recoveryEvent `json:"event"`
}

type recoveryTrace struct {
	Version uint32                `json:"version"`
	History history               `json:"history"`
	Events  []recoveryObservation `json:"events"`
}
