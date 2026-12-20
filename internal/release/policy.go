// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import "time"

type Policy struct {
	Revision string
	MaxAge   time.Duration
	Required []Check
}
