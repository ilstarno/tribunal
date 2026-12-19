//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"errors"
	"os"
	"runtime"
	"syscall"
)

var errScopeVolume = errors.New("strict Windows checkout scope requires a local NTFS volume")

type scopeAccess struct{}

func newScopeAccess(root *os.File) (scopeAccess, error) {
	info, err := scopeInfo(root)
	if err != nil {
		return scopeAccess{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return scopeAccess{}, errSourceChanged
	}
	err = confirmLocalNTFS(syscall.Handle(root.Fd()))
	runtime.KeepAlive(root)
	return scopeAccess{}, err
}

func (scopeAccess) close() {}

func (scopeAccess) read(probe *os.File, initial os.FileInfo, limit int) ([]byte, error) {
	if !initial.Mode().IsRegular() {
		return nil, errSourceChanged
	}
	return readScopedBytes(probe, initial, limit)
}
