// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

func plannedBoolean(selected *resourceChange, field string, wantEnabled bool) status {
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[field]) != 0 {
		return indeterminate
	}
	kind := values[field].Kind()
	if kind != trueKind && kind != falseKind {
		return indeterminate
	}
	if (kind == trueKind) == wantEnabled {
		return satisfied
	}
	return violation
}
