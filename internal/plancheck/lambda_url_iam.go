// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/lambdaurl"
)

const (
	lambdaURLType       = "aws_lambda_function_url"
	lambdaURLIAMControl = lambdaurl.Control
	lambdaURLAuthField  = "authorization_type"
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
	return status(lambdaurl.AssessAuth(value))
}
