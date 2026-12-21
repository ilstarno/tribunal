// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lambdaurl

type Status string

const (
	Control              = "aws-lambda-url-iam-required"
	Satisfied     Status = "satisfied"
	Violation     Status = "violation"
	Indeterminate Status = "indeterminate"
)

type authMode string

const (
	iamAuth authMode = "AWS_IAM"
	noAuth  authMode = "NONE"
)

func AssessAuth(raw string) Status {
	switch authMode(raw) {
	case iamAuth:
		return Satisfied
	case noAuth:
		return Violation
	default:
		return Indeterminate
	}
}
