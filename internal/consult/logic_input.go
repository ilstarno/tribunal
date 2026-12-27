// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"encoding/json/jsontext"
)

type logicInput struct {
	Version int            `json:"version"`
	Kind    frame          `json:"kind"`
	Bundle  jsontext.Value `json:"bundle"`
}
