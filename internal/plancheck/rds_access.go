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
	selected := selectResource(p, address, awsProvider, rdsInstanceType)
	return json.MarshalWrite(out, result{Version: reportVersion, Control: rdsAccessControl, Status: plannedBoolean(selected, rdsPublicAccess, false)})
}
