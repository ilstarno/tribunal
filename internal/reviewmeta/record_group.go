// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

type recordGroup struct {
	ID     string        `xml:"id,attr"`
	Fields []recordField `xml:"field"`
}
