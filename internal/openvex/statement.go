// Project: Tribunal contributors
// Author: Indrit Zeqiri

package openvex

import (
	"context"
	"encoding/json/jsontext"
	"strings"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	vulnerabilityKey = "vulnerability"
	nameKey          = "name"
	productsKey      = "products"
	statusKey        = "status"
	justificationKey = "justification"
	impactKey        = "impact_statement"
	actionKey        = "action_statement"

	componentNotPresent           = "component_not_present"
	codeNotPresent                = "vulnerable_code_not_present"
	codeNotInExecutePath          = "vulnerable_code_not_in_execute_path"
	codeCannotBeControlled        = "vulnerable_code_cannot_be_controlled_by_adversary"
	inlineMitigationsAlreadyExist = "inline_mitigations_already_exist"
)

type status string

const (
	unknown            status = ""
	notAffected        status = "not_affected"
	affected           status = "affected"
	fixed              status = "fixed"
	underInvestigation status = "under_investigation"
)

func readStatement(ctx context.Context, raw jsontext.Value) (status, bool) {
	fields, ok := snapshotjson.Object(raw, vulnerabilityKey, productsKey, statusKey, justificationKey, impactKey, actionKey)
	if !ok {
		return unknown, false
	}
	declared, _ := snapshotjson.String(fields[statusKey])
	value := status(declared)
	if !validStatusFields(value, fields[justificationKey], fields[impactKey], fields[actionKey]) {
		return unknown, false
	}
	vulnerability, ok := snapshotjson.Object(fields[vulnerabilityKey], nameKey)
	name, named := snapshotjson.String(vulnerability[nameKey])
	if !ok || !named || len(name) > maxIdentifier || strings.TrimSpace(name) == "" {
		return unknown, false
	}
	products := 0
	err := eachValue(ctx, fields[productsKey], maxProducts, func(raw jsontext.Value) bool {
		product, ok := snapshotjson.Object(raw, idKey)
		if !ok || !absoluteID(product[idKey]) {
			return false
		}
		products++
		return true
	})
	return value, err == nil && products > 0
}

func validStatusFields(value status, reason, impact, action jsontext.Value) bool {
	hasReason := reason.Kind() != jsontext.KindInvalid
	hasImpact := impact.Kind() != jsontext.KindInvalid
	hasAction := action.Kind() != jsontext.KindInvalid
	if (hasReason && !validReason(reason)) || (hasImpact && !nonblank(impact)) || (hasAction && !nonblank(action)) {
		return false
	}
	switch value {
	case notAffected:
		return hasReason || hasImpact
	case affected:
		return hasAction
	case fixed, underInvestigation:
		return true
	default:
		return false
	}
}

func validReason(raw jsontext.Value) bool {
	value, _ := snapshotjson.String(raw)
	switch value {
	case componentNotPresent, codeNotPresent, codeNotInExecutePath, codeCannotBeControlled, inlineMitigationsAlreadyExist:
		return true
	default:
		return false
	}
}
