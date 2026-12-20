// Project: Tribunal contributors
// Author: Indrit Zeqiri

package publicaccess

type Status string

const (
	Satisfied     Status = "satisfied"
	Violation     Status = "violation"
	Indeterminate Status = "indeterminate"
)

func Evaluate(blockACLs, ignoreACLs, blockPolicy, restrictBuckets Flag) Status {
	verdict := Satisfied
	for _, flag := range [...]Flag{blockACLs, ignoreACLs, blockPolicy, restrictBuckets} {
		switch flag {
		case Disabled:
			return Violation
		case Enabled:
		default:
			verdict = Indeterminate
		}
	}
	return verdict
}
