// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "encoding/json/jsontext"

type affected struct {
	Package  packageID        `json:"package"`
	Versions []string         `json:"versions"`
	Ranges   []jsontext.Value `json:"ranges"`
}
