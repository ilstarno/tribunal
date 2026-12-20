// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"unicode"
)

const (
	planFormat      = "1.2"
	managedMode     = "managed"
	awsProvider     = "registry.terraform.io/hashicorp/aws"
	bucketBlockType = "aws_s3_bucket_public_access_block"
	noOp            = "no-op"
	create          = "create"
	update          = "update"
	controlID       = "aws-s3-bucket-public-access-block"
	reportVersion   = 1
	addressLimit    = 4096
	actionCount     = 1
	trueKind        = 't'
	falseKind       = 'f'
)

var errAddress = errors.New("invalid Terraform resource address")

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

func validAddress(address string) bool {
	if len(address) == 0 || len(address) > addressLimit {
		return false
	}
	for _, r := range address {
		if unicode.IsControl(r) || !unicode.IsPrint(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func evaluateS3(p plan, address string) status {
	if p.Format != planFormat || p.Complete == nil || !*p.Complete ||
		p.Errored == nil || *p.Errored || hasDeferred(p.Deferred) {
		return indeterminate
	}
	var selected *resourceChange
	for i := range p.Changes {
		candidate := &p.Changes[i]
		if candidate.Address != address {
			continue
		}
		if selected != nil {
			return indeterminate
		}
		selected = candidate
	}
	if selected == nil || selected.Provider != awsProvider || selected.Type != bucketBlockType ||
		selected.Mode != managedMode || len(selected.Deposed) != 0 {
		return indeterminate
	}
	return evaluateFlags(selected.Change)
}

func evaluateFlags(c change) status {
	if len(c.Actions) != actionCount || c.Values.Kind() != objectKind || c.Unknown.Kind() != objectKind {
		return indeterminate
	}
	switch c.Actions[0] {
	case noOp, create, update:
	default:
		return indeterminate
	}
	var values, unknowns map[string]jsontext.Value
	if json.Unmarshal(c.Values, &values) != nil || json.Unmarshal(c.Unknown, &unknowns) != nil {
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

func hasDeferred(raw jsontext.Value) bool {
	if len(raw) == 0 {
		return false
	}
	const arrayKind = '['
	if raw.Kind() != arrayKind {
		return true
	}
	var items []jsontext.Value
	return json.Unmarshal(raw, &items) != nil || len(items) != 0
}
