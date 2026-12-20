// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import "encoding/json/jsontext"

type plan struct {
	Format   string           `json:"format_version"`
	Complete *bool            `json:"complete"`
	Errored  *bool            `json:"errored"`
	Deferred jsontext.Value   `json:"deferred_changes"`
	Changes  []resourceChange `json:"resource_changes"`
}
