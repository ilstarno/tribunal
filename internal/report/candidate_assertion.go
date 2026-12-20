// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

const (
	candidateSuite          = "tribunal"
	candidateClass          = "tribunal.review"
	candidateAssertionName  = "candidate budget"
	candidateFailureMessage = "recorded candidates exceed the configured budget"
)

type CandidateAssertion struct {
	Count  int
	Budget uint64
}

func (a CandidateAssertion) exceeded() bool {
	return uint64(a.Count) > a.Budget
}
