//go:build !linux && !darwin

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "os"

func openSafe(root *os.Root, name string) (*os.File, error) {
	metadata, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !metadata.Mode().IsRegular() && !metadata.IsDir() {
		return nil, errSourceChanged
	}
	return root.Open(name)
}
