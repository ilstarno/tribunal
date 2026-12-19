//go:build (linux || windows) && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"bytes"
	"errors"
	"io/fs"
	"os"

	"github.com/ilstarno/tribunal/internal/scan/ignore"
)

const (
	gitIgnoreFile     = ".gitignore"
	contextIgnoreFile = ".contextgraphignore"
)

func scopePolicy(root *os.File, access scopeAccess) (ignore.Policy, error) {
	project, err := readIgnore(root, access, gitIgnoreFile)
	if err != nil {
		return ignore.Policy{}, err
	}
	local, err := readIgnore(root, access, contextIgnoreFile)
	if err != nil {
		return ignore.Policy{}, err
	}
	return ignore.Read(bytes.NewReader(project), bytes.NewReader(local))
}

func readIgnore(root *os.File, access scopeAccess, name string) ([]byte, error) {
	probe, err := scopeProbe(root, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer probe.Close()
	info, err := scopeInfo(probe)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > ignore.MaxSourceBytes {
		return nil, errSourceChanged
	}
	return access.read(probe, info, ignore.MaxSourceBytes)
}
