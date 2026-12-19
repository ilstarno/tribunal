//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

type ntUnicodeString struct {
	length   uint16
	capacity uint16
	buffer   *uint16
}
