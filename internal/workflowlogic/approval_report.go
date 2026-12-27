// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const approvalIndependenceRule = "requester-not-approver"

type approvalReport struct {
	Version                uint32         `json:"version"`
	Evidence               evidenceSource `json:"evidence"`
	History                history        `json:"history"`
	Rule                   string         `json:"rule"`
	Approvals              int            `json:"approvals"`
	ComparedApprovals      int            `json:"compared_approvals"`
	SharedActorApprovals   int            `json:"shared_actor_approvals"`
	FirstViolationSequence uint32         `json:"first_violation_sequence,omitzero"`
	Outcome                outcome        `json:"outcome"`
}

func (r approvalReport) verdict() outcome {
	switch {
	case r.SharedActorApprovals > 0:
		return violation
	case r.Approvals == 0:
		return notObserved
	case r.History == partialHistory || r.ComparedApprovals != r.Approvals:
		return inconclusive
	default:
		return satisfied
	}
}

func (r *approvalReport) observe(item approvalObservation, requester *string) {
	r.Approvals++
	if requester == nil || item.Actor == nil {
		return
	}
	r.ComparedApprovals++
	if *requester != *item.Actor {
		return
	}
	if r.SharedActorApprovals == 0 {
		r.FirstViolationSequence = item.Sequence
	}
	r.SharedActorApprovals++
}
