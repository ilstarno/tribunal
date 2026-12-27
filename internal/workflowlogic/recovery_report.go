// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const recoveryRule = "failed-operation-recovery-before-closure"

type recoveryReport struct {
	Version               uint32         `json:"version"`
	Evidence              evidenceSource `json:"evidence"`
	History               history        `json:"history"`
	Rule                  string         `json:"rule"`
	FailureSequence       uint32         `json:"failure_sequence,omitzero"`
	ClosureSequence       uint32         `json:"closure_sequence,omitzero"`
	FirstRestoredSequence uint32         `json:"first_restored_sequence,omitzero"`
	FirstHandoffSequence  uint32         `json:"first_handoff_sequence,omitzero"`
	Outcome               outcome        `json:"outcome"`
}

func (r recoveryReport) verdict() outcome {
	switch {
	case r.History == partialHistory:
		return inconclusive
	case r.FailureSequence == 0 || r.ClosureSequence == 0:
		return notObserved
	case r.FirstRestoredSequence != 0 || r.FirstHandoffSequence != 0:
		return satisfied
	default:
		return violation
	}
}

func (r *recoveryReport) observe(item recoveryObservation) bool {
	if r.ClosureSequence != 0 {
		return false
	}
	switch item.Event {
	case recoveryFailed:
		if r.FailureSequence != 0 {
			return false
		}
		r.FailureSequence = item.Sequence
	case recoveryRestored:
		if r.FailureSequence != 0 && r.FirstRestoredSequence == 0 {
			r.FirstRestoredSequence = item.Sequence
		}
	case recoveryHandoff:
		if r.FailureSequence != 0 && r.FirstHandoffSequence == 0 {
			r.FirstHandoffSequence = item.Sequence
		}
	case recoveryClosed:
		r.ClosureSequence = item.Sequence
	default:
		return false
	}
	return true
}
