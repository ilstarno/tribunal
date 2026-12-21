// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import "github.com/ilstarno/tribunal/internal/snapshotjson"

func plannedString(selected *resourceChange, field string) (string, bool) {
	if selected == nil {
		return "", false
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[field]) != 0 {
		return "", false
	}
	return snapshotjson.String(values[field])
}
