// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"io"
	"os"
	"path/filepath"
)

func readSource(root *os.Root, name string, expected os.FileInfo) ([]byte, error) {
	if !expected.Mode().IsRegular() {
		return nil, errSourceChanged
	}
	if expected.Size() > maxSourceBytes {
		return nil, ErrSourceSize
	}
	file, err := openSafe(root, filepath.FromSlash(name))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !actual.Mode().IsRegular() || !os.SameFile(expected, actual) {
		return nil, errSourceChanged
	}
	src, err := io.ReadAll(io.LimitReader(file, maxSourceBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > maxSourceBytes {
		return nil, ErrSourceSize
	}
	return src, nil
}
