// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import "time"

type Input struct {
	Subject  Subject
	Policy   Policy
	At       time.Time
	Receipts []Receipt
}

func (in Input) ExpectsEvidence(subject Subject, policyRevision string, check Check, observedAt time.Time) bool {
	required, valid := checksFor(in)
	expected, present := required[check.Name]
	return valid && present && expected == check && subject == in.Subject &&
		policyRevision == in.Policy.Revision && fresh(in.At, observedAt, in.Policy.MaxAge)
}
