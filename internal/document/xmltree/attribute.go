// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

import "encoding/xml"

type Attribute struct {
	Name    xml.Name
	Lexical xml.Name
	Value   string
}
