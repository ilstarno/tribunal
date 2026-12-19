//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "syscall"

type ntObjectAttributes struct {
	length                   uint32
	root                     syscall.Handle
	name                     *ntUnicodeString
	attributes               uint32
	securityDescriptor       uintptr
	securityQualityOfService uintptr
}
