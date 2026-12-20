// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"unicode"
)

const (
	planFormat    = "1.2"
	managedMode   = "managed"
	awsProvider   = "registry.terraform.io/hashicorp/aws"
	addressLimit  = 4096
	reportVersion = 1
	actionCount   = 1
	noOp          = "no-op"
	create        = "create"
	update        = "update"
	trueKind      = 't'
	falseKind     = 'f'
)

var errAddress = errors.New("invalid Terraform resource address")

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

func selectResource(p plan, address, provider, resourceType string) *resourceChange {
	if p.Format != planFormat || p.Complete == nil || !*p.Complete ||
		p.Errored == nil || *p.Errored || hasDeferred(p.Deferred) {
		return nil
	}
	var selected *resourceChange
	for i := range p.Changes {
		candidate := &p.Changes[i]
		if candidate.Address != address {
			continue
		}
		if selected != nil {
			return nil
		}
		selected = candidate
	}
	if selected == nil || selected.Provider != provider || selected.Type != resourceType ||
		selected.Mode != managedMode || len(selected.Deposed) != 0 {
		return nil
	}
	return selected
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
