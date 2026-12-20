// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

func changeFields(c change) (map[string]jsontext.Value, map[string]jsontext.Value, bool) {
	if len(c.Actions) != actionCount || c.Values.Kind() != objectKind || c.Unknown.Kind() != objectKind {
		return nil, nil, false
	}
	switch c.Actions[0] {
	case noOp, create, update:
	default:
		return nil, nil, false
	}
	var values, unknowns map[string]jsontext.Value
	if json.Unmarshal(c.Values, &values) != nil || json.Unmarshal(c.Unknown, &unknowns) != nil {
		return nil, nil, false
	}
	return values, unknowns, true
}
