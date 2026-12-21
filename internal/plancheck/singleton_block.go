// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

const (
	arrayKind          = '['
	singletonBlockSize = 1
	singletonBlockItem = 0
)

func singletonBlockFields(raw jsontext.Value) (map[string]jsontext.Value, bool) {
	var block [singletonBlockSize]jsontext.Value
	if raw.Kind() != arrayKind || json.Unmarshal(raw, &block) != nil ||
		block[singletonBlockItem].Kind() != objectKind {
		return nil, false
	}
	var fields map[string]jsontext.Value
	if json.Unmarshal(block[singletonBlockItem], &fields) != nil {
		return nil, false
	}
	return fields, true
}
