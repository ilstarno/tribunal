// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

const (
	maxSnapshotBytes = 64 << 10
	maxSnapshotDepth = 24
)

func matchesInt(raw jsontext.Value, expected int) bool {
	var actual int
	return raw.Kind() == jsontext.KindNumber && json.Unmarshal(raw, &actual) == nil && actual == expected
}
