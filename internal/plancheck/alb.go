// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	albResourceType = "aws_lb"
	albControlID    = "aws-alb-internal-scheme"
	lbTypeField     = "load_balancer_type"
	internalField   = "internal"
	applicationType = "application"
)

func WritePrivateALB(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result{Version: reportVersion, Control: albControlID, Status: evaluatePrivateALB(p, address)})
}

func evaluatePrivateALB(p plan, address string) status {
	selected := selectResource(p, address, awsProvider, albResourceType)
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok {
		return indeterminate
	}
	if len(unknowns[lbTypeField]) != 0 || len(unknowns[internalField]) != 0 {
		return indeterminate
	}
	var lbType string
	if json.Unmarshal(values[lbTypeField], &lbType) != nil || lbType != applicationType {
		return indeterminate
	}
	switch values[internalField].Kind() {
	case trueKind:
		return satisfied
	case falseKind:
		return violation
	default:
		return indeterminate
	}
}
