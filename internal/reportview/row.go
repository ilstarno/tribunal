// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import "github.com/ilstarno/tribunal/internal/casefile"

type row struct {
	Case      casefile.ID
	Rule      string
	Path      string
	Line      uint32
	Reference string
}
