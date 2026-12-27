// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

import "errors"

var (
	ErrPackage = errors.New("invalid or unsupported review package")
	ErrDigest  = errors.New("review package digest does not match")
)
