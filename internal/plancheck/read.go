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
	var p plan
	if err := ctx.Err(); err != nil {
		return p, err
	}
	body, err := io.ReadAll(io.LimitReader(in, planLimit+1))
	if err != nil || len(body) > planLimit || !validPlanJSON(body) {
		return p, errInvalidPlan
	}
	if err := ctx.Err(); err != nil {
		return p, err
	}
	if err := json.Unmarshal(body, &p); err != nil {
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
