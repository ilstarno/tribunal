// Project: Tribunal contributors
// Author: Indrit Zeqiri

package npm

import "errors"

var (
	ErrLimit              = errors.New("npm lock exceeds inventory limits")
	ErrInvalidLock        = errors.New("invalid npm lock or package identity")
	ErrUnsupportedVersion = errors.New("unsupported npm lock version")
	ErrUnsupportedLayout  = errors.New("unsupported npm lock layout")
)
