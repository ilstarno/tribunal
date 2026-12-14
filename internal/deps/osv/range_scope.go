// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "encoding/json/jsontext"

type rangeScope struct {
	Type             string         `json:"type"`
	Events           jsontext.Value `json:"events"`
	Repo             string         `json:"repo"`
	DatabaseSpecific jsontext.Value `json:"database_specific"`
}
