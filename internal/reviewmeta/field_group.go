// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"encoding/xml"
	"strings"
)

type FieldGroup struct {
	XMLName xml.Name `xml:"field-group"`
	ID      string   `xml:"id,attr"`
	Version int      `xml:"version,attr"`
	Fields  []Field  `xml:"field"`
}

func validateGroup(g FieldGroup, name string) bool {
	if g.XMLName.Space != "" || g.ID != name || !catalogID.MatchString(g.ID) || g.Version != Version || len(g.Fields) == 0 {
		return false
	}
	for _, field := range g.Fields {
		if !catalogID.MatchString(field.ID) || !field.Kind.valid() || strings.TrimSpace(field.Description) == "" {
			return false
		}
	}
	return true
}
