// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxProofBytes = 64 << 10
	maxDomain     = 32
	schema        = 1
	property      = "finite-authorization-equivalence"
	matched       = "proven-for-model"
	differed      = "policy-mismatch"
)

var errModel = errors.New("invalid finite authorization model")

func Check(ctx context.Context, in io.Reader, out io.Writer) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	raw, err := io.ReadAll(io.LimitReader(in, maxProofBytes+1))
	if err != nil {
		return false, err
	}
	var input model
	if len(raw) > maxProofBytes || json.Unmarshal(raw, &input, json.RejectUnknownMembers(true)) != nil ||
		input.Required == nil || input.Actual == nil {
		return false, errModel
	}
	roles, ok := domain(input.Roles)
	if !ok {
		return false, errModel
	}
	actions, ok := domain(input.Actions)
	if !ok {
		return false, errModel
	}
	expected, ok := permissionSet(input.Required, roles, actions)
	if !ok {
		return false, errModel
	}
	modeled, ok := permissionSet(input.Actual, roles, actions)
	if !ok {
		return false, errModel
	}
	result, err := enumerate(ctx, input, expected, modeled)
	if err != nil {
		return false, err
	}
	digest := sha256.Sum256(raw)
	result.ModelSHA256 = hex.EncodeToString(digest[:])
	return result.Status == matched, json.MarshalWrite(out, result)
}

func domain(labels []string) (map[string]bool, bool) {
	if len(labels) == 0 || len(labels) > maxDomain {
		return nil, false
	}
	set := make(map[string]bool, len(labels))
	for _, value := range labels {
		if !platform.ValidRule(value) || set[value] {
			return nil, false
		}
		set[value] = true
	}
	return set, true
}

func permissionSet(rows []rule, roles, actions map[string]bool) (map[rule]bool, bool) {
	set := make(map[rule]bool, len(rows))
	for _, row := range rows {
		if !roles[row.Role] || !actions[row.Action] || (row.Relation != sameTenant && row.Relation != crossTenant) || set[row] {
			return nil, false
		}
		set[row] = true
	}
	return set, true
}

func enumerate(ctx context.Context, input model, expected, modeled map[rule]bool) (certificate, error) {
	result := certificate{Version: schema, Property: property, Status: matched, Mismatches: make([]decision, 0)}
	for _, role := range input.Roles {
		for _, act := range input.Actions {
			for _, relation := range [...]relationship{sameTenant, crossTenant} {
				if err := ctx.Err(); err != nil {
					return certificate{}, err
				}
				result.Checked++
				key := rule{Role: role, Action: act, Relation: relation}
				if expected[key] != modeled[key] {
					result.Status = differed
					result.Mismatches = append(result.Mismatches, decision{Role: role, Action: act, Relation: relation, Expected: expected[key], Modeled: modeled[key]})
				}
			}
		}
	}
	return result, nil
}
