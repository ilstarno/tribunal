// Project: Tribunal contributors
// Author: Indrit Zeqiri

package casefile

import "errors"

var (
	ErrInvalidID          = errors.New("invalid case id")
	ErrInvalidFinding     = errors.New("invalid case finding")
	ErrUnsupportedVersion = errors.New("unsupported case version")
	ErrIdentityMismatch   = errors.New("case identity mismatch")
)
