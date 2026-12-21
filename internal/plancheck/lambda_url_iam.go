// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

type lambdaURLAuth string

const (
	lambdaURLType                     = "aws_lambda_function_url"
	lambdaURLIAMControl               = "aws-lambda-url-iam-required"
	lambdaURLAuthField                = "authorization_type"
	lambdaURLAuthIAM    lambdaURLAuth = "AWS_IAM"
	lambdaURLAuthNone   lambdaURLAuth = "NONE"
)

func WriteLambdaURLIAM(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	selected := selectResource(p, address, awsProvider, lambdaURLType)
	return json.MarshalWrite(out, result{
		Version: reportVersion, Control: lambdaURLIAMControl, Status: evaluateLambdaURLIAM(selected),
	})
}

func evaluateLambdaURLIAM(selected *resourceChange) status {
	value, ok := plannedString(selected, lambdaURLAuthField)
	if !ok {
		return indeterminate
	}
	switch lambdaURLAuth(value) {
	case lambdaURLAuthIAM:
		return satisfied
	case lambdaURLAuthNone:
		return violation
	default:
		return indeterminate
	}
}
