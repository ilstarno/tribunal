// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

func disabledBoolean(selected *resourceChange, field string) status {
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[field]) != 0 {
		return indeterminate
	}
	switch values[field].Kind() {
	case falseKind:
		return satisfied
	case trueKind:
		return violation
	default:
		return indeterminate
	}
}
