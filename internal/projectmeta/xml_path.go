// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import "encoding/xml"

type xmlPath []xml.Name

func (p xmlPath) matches(names ...string) bool {
	if len(p) != len(names)+1 {
		return false
	}
	for i, name := range names {
		if p[i+1].Local != name {
			return false
		}
	}
	return true
}
