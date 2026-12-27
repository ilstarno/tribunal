// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "errors"

var (
	ErrFinding    = errors.New("invalid consultation finding")
	ErrResponse   = errors.New("invalid consultation response")
	errSQLInput   = errors.New("invalid SQL consultation input")
	errLogicInput = errors.New("invalid workflow consultation input")
)
