//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"bytes"
	"errors"
	"os"
	"syscall"

	"github.com/ilstarno/tribunal/internal/scan/ignore"
)

const (
	gitIgnoreFile     = ".gitignore"
	contextIgnoreFile = ".contextgraphignore"
)

func scopePolicy(root, descriptors *os.File) (ignore.Policy, error) {
	project, err := readIgnore(root, descriptors, gitIgnoreFile)
	if err != nil {
		return ignore.Policy{}, err
	}
	local, err := readIgnore(root, descriptors, contextIgnoreFile)
	if err != nil {
		return ignore.Policy{}, err
	}
	return ignore.Read(bytes.NewReader(project), bytes.NewReader(local))
}

func readIgnore(root, descriptors *os.File, name string) ([]byte, error) {
	probe, err := scopeAt(root, name, probeFlags)
	if errors.Is(err, syscall.ENOENT) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer probe.Close()
	info, err := probe.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > ignore.MaxSourceBytes {
		return nil, errSourceChanged
	}
	return readScopedFile(descriptors, probe, info, ignore.MaxSourceBytes)
}
