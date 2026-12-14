// Project: Tribunal contributors
// Author: Indrit Zeqiri

package casefile

import "errors"

var (
	ErrInvalidFinding     = errors.New("invalid case finding")
	ErrUnsupportedVersion = errors.New("unsupported case version")
	ErrIdentityMismatch   = errors.New("case identity mismatch")
)
