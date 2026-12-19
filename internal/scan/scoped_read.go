//go:build (linux || windows) && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"io"
	"os"
)

func readScopedBytes(file *os.File, initial os.FileInfo, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	final, err := scopeInfo(file)
	if err != nil {
		return nil, err
	}
	if !final.Mode().IsRegular() || len(data) > limit || int64(len(data)) != final.Size() || !sameMetadata(initial, final) {
		return nil, errSourceChanged
	}
	return data, nil
}

func sameMetadata(a, b os.FileInfo) bool {
	return a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
