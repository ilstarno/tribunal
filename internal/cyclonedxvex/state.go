// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cyclonedxvex

import (
	"encoding/json/jsontext"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	analysisKey = "analysis"
	stateKey    = "state"
)

type state string

const (
	invalidState         state = ""
	resolved             state = "resolved"
	resolvedWithPedigree state = "resolved_with_pedigree"
	exploitable          state = "exploitable"
	inTriage             state = "in_triage"
	falsePositive        state = "false_positive"
	notAffected          state = "not_affected"
	notStated            state = "not_stated"
)

func analysisState(raw jsontext.Value) state {
	fields, ok := snapshotjson.Object(raw, analysisKey)
	if !ok {
		return invalidState
	}
	analysis, present := fields[analysisKey]
	if !present {
		return notStated
	}
	fields, ok = snapshotjson.Object(analysis, stateKey)
	if !ok {
		return invalidState
	}
	declared, present := fields[stateKey]
	if !present {
		return notStated
	}
	value, _ := snapshotjson.String(declared)
	switch typed := state(value); typed {
	case resolved, resolvedWithPedigree, exploitable, inTriage, falsePositive, notAffected:
		return typed
	default:
		return invalidState
	}
}
