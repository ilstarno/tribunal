// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/publicaccess"
)

const (
	bucketBlockType      = "aws_s3_bucket_public_access_block"
	controlID            = "aws-s3-bucket-public-access-block"
	blockACLsField       = "block_public_acls"
	ignoreACLsField      = "ignore_public_acls"
	blockPolicyField     = "block_public_policy"
	restrictBucketsField = "restrict_public_buckets"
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
	flag := func(field string) publicaccess.Flag {
		if _, unknown := unknowns[field]; unknown {
			return publicaccess.Unknown
		}
		switch values[field].Kind() {
		case trueKind:
			return publicaccess.Enabled
		case falseKind:
			return publicaccess.Disabled
		default:
			return publicaccess.Unknown
		}
	}
	return status(publicaccess.Evaluate(flag(blockACLsField), flag(ignoreACLsField), flag(blockPolicyField), flag(restrictBucketsField)))
}
