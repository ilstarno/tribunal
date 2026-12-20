// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
)

const (
	planLimit  = 8 << 20
	depthLimit = 64
	objectKind = '{'
)

var errInvalidPlan = errors.New("invalid or oversized Terraform plan JSON")

func readPlan(ctx context.Context, in io.Reader) (plan, error) {
	body, err := readPlanBytes(ctx, in)
	if err != nil {
		return plan{}, err
	}
	return decodePlan(body)
}

func readPlanBytes(ctx context.Context, in io.Reader) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(in, planLimit+1))
	if err != nil || len(body) > planLimit {
		return nil, errInvalidPlan
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return body, nil
}

func decodePlan(body []byte) (plan, error) {
	var p plan
	if !validPlanJSON(body) || json.Unmarshal(body, &p) != nil {
		return p, errInvalidPlan
	}
	return p, nil
}

func validPlanJSON(body []byte) bool {
	d := jsontext.NewDecoder(bytes.NewReader(body))
	if d.PeekKind() != objectKind {
		return false
	}
	for {
		if _, err := d.ReadToken(); err != nil || d.StackDepth() > depthLimit {
			return false
		}
		if d.StackDepth() == 0 {
			_, err := d.ReadToken()
			return err == io.EOF
		}
	}
}
