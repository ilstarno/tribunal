// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const cancellationRule = "no-commit-after-cancellation"

type cancellationReport struct {
	Version                 uint32         `json:"version"`
	Evidence                evidenceSource `json:"evidence"`
	History                 history        `json:"history"`
	Rule                    string         `json:"rule"`
	Cancellations           int            `json:"cancellation_observations"`
	Commits                 int            `json:"commit_observations"`
	PostCancellationCommits int            `json:"post_cancellation_commits"`
	FirstViolationSequence  uint32         `json:"first_violation_sequence,omitzero"`
	Outcome                 outcome        `json:"outcome"`
}

func (r cancellationReport) verdict() outcome {
	switch {
	case r.PostCancellationCommits > 0:
		return violation
	case r.Commits == 0 && r.Cancellations == 0:
		return notObserved
	case r.History == partialHistory:
		return inconclusive
	case r.Cancellations == 0 || r.Commits == 0:
		return notObserved
	default:
		return satisfied
	}
}

func (r *cancellationReport) observe(item lifecycleObservation) bool {
	switch item.Event {
	case effectiveCancellation:
		r.Cancellations++
	case actionCommitted:
		r.Commits++
		if r.Cancellations > 0 {
			if r.PostCancellationCommits == 0 {
				r.FirstViolationSequence = item.Sequence
			}
			r.PostCancellationCommits++
		}
	default:
		return false
	}
	return true
}
