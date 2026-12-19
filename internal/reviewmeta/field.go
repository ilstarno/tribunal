// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

type Field struct {
	ID          string `xml:"id,attr"`
	Kind        Kind   `xml:"kind,attr"`
	Description string `xml:"description,attr"`
}
