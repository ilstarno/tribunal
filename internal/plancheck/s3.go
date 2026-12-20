// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	bucketBlockType = "aws_s3_bucket_public_access_block"
	controlID       = "aws-s3-bucket-public-access-block"
)

func WriteS3(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result{Version: reportVersion, Control: controlID, Status: evaluateS3(p, address)})
}

func evaluateS3(p plan, address string) status {
	selected := selectResource(p, address, awsProvider, bucketBlockType)
	if selected == nil {
		return indeterminate
	}
	return evaluateFlags(selected.Change)
}

func evaluateFlags(c change) status {
	values, unknowns, ok := changeFields(c)
	if !ok {
		return indeterminate
	}
	fields := [...]string{"block_public_acls", "block_public_policy", "ignore_public_acls", "restrict_public_buckets"}
	verdict := satisfied
	for _, field := range fields {
		if _, unknown := unknowns[field]; unknown {
			if verdict != violation {
				verdict = indeterminate
			}
			continue
		}
		switch values[field].Kind() {
		case trueKind:
		case falseKind:
			verdict = violation
		default:
			if verdict != violation {
				verdict = indeterminate
			}
		}
	}
	return verdict
}
