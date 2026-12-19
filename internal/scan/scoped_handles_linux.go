//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
)

const (
	openPath           = 0x200000
	procSuperMagic     = 0x9fa0
	processDescriptors = "/proc/self/fd"
	directoryFlags     = syscall.O_RDONLY | syscall.O_DIRECTORY | syscall.O_CLOEXEC | syscall.O_NOFOLLOW
	probeFlags         = openPath | syscall.O_CLOEXEC | syscall.O_NOFOLLOW
)

func scopeDirectory(name string) (*os.File, error) {
	fd, err := syscall.Open(name, directoryFlags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func scopeAt(parent *os.File, name string, flags int) (*os.File, error) {
	fd, err := syscall.Openat(int(parent.Fd()), name, flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func descriptorDirectory() (*os.File, error) {
	entries, err := scopeDirectory(processDescriptors)
	if err != nil {
		return nil, err
	}
	var stat syscall.Statfs_t
	if err := syscall.Fstatfs(int(entries.Fd()), &stat); err != nil {
		entries.Close()
		return nil, err
	}
	if stat.Type != procSuperMagic {
		entries.Close()
		return nil, fmt.Errorf("descriptor directory is not procfs")
	}
	return entries, nil
}

func (a scopeAccess) read(probe *os.File, expected os.FileInfo, limit int) ([]byte, error) {
	// reopen the pinned regular inode rather than resolving the repository path twice
	file, err := scopeAt(a.descriptors, strconv.FormatUint(uint64(probe.Fd()), 10), syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NONBLOCK)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	initial, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !initial.Mode().IsRegular() || !os.SameFile(initial, expected) || !sameMetadata(initial, expected) {
		return nil, errSourceChanged
	}
	return readScopedBytes(file, initial, limit)
}

func scopeProbe(parent *os.File, name string) (*os.File, error) {
	return scopeAt(parent, name, probeFlags)
}

func scopeInfo(file *os.File) (os.FileInfo, error) {
	return file.Stat()
}

func scopeListHandle(probe *os.File) (*os.File, error) {
	return scopeAt(probe, checkoutRoot, directoryFlags)
}

type scopeAccess struct {
	descriptors *os.File
}

func newScopeAccess(_ *os.File) (scopeAccess, error) {
	descriptors, err := descriptorDirectory()
	return scopeAccess{descriptors: descriptors}, err
}

func (a scopeAccess) close() {
	a.descriptors.Close()
}
