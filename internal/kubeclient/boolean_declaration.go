// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import "encoding/json/jsontext"

type BooleanDeclaration uint8

const (
	Unobserved BooleanDeclaration = iota
	Omitted
	ExplicitFalse
	ExplicitTrue
)

func booleanDeclaration(value jsontext.Value) (BooleanDeclaration, error) {
	switch value.Kind() {
	case jsontext.KindInvalid:
		return Omitted, nil
	case jsontext.KindFalse:
		return ExplicitFalse, nil
	case jsontext.KindTrue:
		return ExplicitTrue, nil
	default:
		return Unobserved, ErrSnapshot
	}
}
