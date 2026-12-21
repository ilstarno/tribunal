// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type approvalEventKind string

const (
	approvalRequested approvalEventKind = "requested"
	approvalGranted   approvalEventKind = "approved"
)

type approvalObservation struct {
	Sequence uint32            `json:"sequence"`
	Kind     approvalEventKind `json:"event"`
	Actor    *string           `json:"actor_id"`
}
