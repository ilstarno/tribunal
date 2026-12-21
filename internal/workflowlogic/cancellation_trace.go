// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type lifecycleEvent string

const (
	effectiveCancellation lifecycleEvent = "cancellation-effective"
	actionCommitted       lifecycleEvent = "action-committed"
)

type lifecycleObservation struct {
	Sequence uint32         `json:"sequence"`
	Event    lifecycleEvent `json:"event"`
}

type cancellationTrace struct {
	Version uint32                 `json:"version"`
	History history                `json:"history"`
	Events  []lifecycleObservation `json:"events"`
}
