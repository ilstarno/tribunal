// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	rdsInstanceType  = "aws_db_instance"
	rdsAccessControl = "aws-rds-public-access-disabled"
	rdsPublicAccess  = "publicly_accessible"
)

func WriteRDSAccess(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result{Version: reportVersion, Control: rdsAccessControl, Status: evaluateRDSAccess(p, address)})
}

func evaluateRDSAccess(p plan, address string) status {
	selected := selectResource(p, address, awsProvider, rdsInstanceType)
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[rdsPublicAccess]) != 0 {
		return indeterminate
	}
	switch values[rdsPublicAccess].Kind() {
	case falseKind:
		return satisfied
	case trueKind:
		return violation
	default:
		return indeterminate
	}
}
