//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "os"

type scopeFileInfo struct {
	os.FileInfo
	mode os.FileMode
}

func (f scopeFileInfo) Mode() os.FileMode { return f.mode }
func (f scopeFileInfo) IsDir() bool       { return f.mode.IsDir() }
