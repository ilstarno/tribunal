// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gomod

import "github.com/ilstarno/tribunal/internal/deps"

type Manifest struct {
	GoVersion string
	Toolchain string
	Direct    []deps.Dependency
	Indirect  int
}
