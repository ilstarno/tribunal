// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import "encoding/json/jsontext"

type change struct {
	Actions []string       `json:"actions"`
	Values  jsontext.Value `json:"after"`
	Unknown jsontext.Value `json:"after_unknown"`
}
