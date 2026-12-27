// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import "encoding/json/jsontext"

type bundleCase struct {
	Family   FamilyID       `json:"family"`
	Trace    jsontext.Value `json:"trace"`
	MaxUnits jsontext.Value `json:"max_units,omitzero"`
}
