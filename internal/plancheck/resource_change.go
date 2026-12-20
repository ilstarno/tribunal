// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import "encoding/json/jsontext"

type resourceChange struct {
	Address  string         `json:"address"`
	Mode     string         `json:"mode"`
	Type     string         `json:"type"`
	Provider string         `json:"provider_name"`
	Deposed  jsontext.Value `json:"deposed"`
	Change   change         `json:"change"`
}
