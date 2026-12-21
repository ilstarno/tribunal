// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

type metadataEndpoint string
type metadataTokens string

const (
	ec2InstanceType                      = "aws_instance"
	ec2MetadataControl                   = "aws-ec2-imdsv1-disabled"
	ec2MetadataOptions                   = "metadata_options"
	ec2HTTPEndpoint                      = "http_endpoint"
	ec2HTTPTokens                        = "http_tokens"
	ec2MetadataEnabled  metadataEndpoint = "enabled"
	ec2MetadataDisabled metadataEndpoint = "disabled"
	ec2TokensRequired   metadataTokens   = "required"
	ec2TokensOptional   metadataTokens   = "optional"
)

func WriteEC2Metadata(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	selected := selectResource(p, address, awsProvider, ec2InstanceType)
	return json.MarshalWrite(out, result{
		Version: reportVersion, Control: ec2MetadataControl, Status: evaluateEC2Metadata(selected),
	})
}

func evaluateEC2Metadata(selected *resourceChange) status {
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok {
		return indeterminate
	}
	settings, ok := singletonBlockFields(values[ec2MetadataOptions])
	if !ok {
		return indeterminate
	}
	mask, ok := metadataMask(unknowns[ec2MetadataOptions])
	if !ok || len(mask[ec2HTTPEndpoint]) != 0 {
		return indeterminate
	}
	endpoint, ok := snapshotjson.String(settings[ec2HTTPEndpoint])
	if !ok {
		return indeterminate
	}
	switch metadataEndpoint(endpoint) {
	case ec2MetadataDisabled:
		return satisfied
	case ec2MetadataEnabled:
		return ec2RequiredTokens(settings[ec2HTTPTokens], mask[ec2HTTPTokens])
	default:
		return indeterminate
	}
}

func metadataMask(raw jsontext.Value) (map[string]jsontext.Value, bool) {
	if len(raw) == 0 {
		return nil, true
	}
	mask, ok := singletonBlockFields(raw)
	if !ok {
		return nil, false
	}
	tokenMask := mask[ec2HTTPTokens]
	return mask, len(tokenMask) == 0 || tokenMask.Kind() == trueKind
}

func ec2RequiredTokens(value, mask jsontext.Value) status {
	if len(mask) != 0 {
		return indeterminate
	}
	tokens, ok := snapshotjson.String(value)
	if !ok {
		return indeterminate
	}
	switch metadataTokens(tokens) {
	case ec2TokensRequired:
		return satisfied
	case ec2TokensOptional:
		return violation
	default:
		return indeterminate
	}
}
