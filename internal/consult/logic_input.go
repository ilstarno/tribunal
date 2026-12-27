// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"encoding/json/jsontext"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const (
	logicInputFrame    frame = "logic-input"
	maxLogicInputFrame       = workflowlogic.MaxBundleBytes + 4096
)

type logicInput struct {
	Version int            `json:"version"`
	Kind    frame          `json:"kind"`
	Bundle  jsontext.Value `json:"bundle"`
}
