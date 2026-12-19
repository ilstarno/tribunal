// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

const (
	success             = 0
	failure             = 1
	usage               = 2
	mismatchExit        = 3
	candidateBudgetExit = 4
)

type exitCodes struct {
	Success                 int `json:"success"`
	Failure                 int `json:"failure"`
	Usage                   int `json:"usage"`
	PolicyMismatch          int `json:"policy_mismatch"`
	CandidateBudgetExceeded int `json:"candidate_budget_exceeded"`
}
