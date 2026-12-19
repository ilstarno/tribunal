//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

type ntIOStatus struct {
	status      uintptr
	information uintptr
}
