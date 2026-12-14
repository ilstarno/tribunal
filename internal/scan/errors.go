// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "errors"

var (
	ErrPath          = errors.New("expected a checkout-relative source path")
	ErrSourceSize    = errors.New("source exceeds size limit")
	ErrSourceSyntax  = errors.New("source is not valid Go syntax")
	ErrFindingsLimit = errors.New("source exceeds the findings limit")
)
