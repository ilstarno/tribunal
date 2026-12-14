// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "errors"

var (
	ErrFinding  = errors.New("invalid consultation finding")
	ErrResponse = errors.New("invalid consultation response")
)
