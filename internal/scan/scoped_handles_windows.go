//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	ntFileOpen            = 1
	ntFileGenericRead     = 0x00120089
	ntSynchronousNonalert = 0x20
	ntOpenReparsePoint    = syscall.FILE_FLAG_OPEN_REPARSE_POINT
	volumeNameGUID        = 1
	volumeGUIDPrefix      = `\\?\Volume{`
	ntfsName              = "NTFS"
	windowsPathCapacity   = 32768
	fileSystemCapacity    = 32
	singleLink            = 1
	winDriveNameBytes     = 2
	winDriveRemovable     = 2
	winDriveFixed         = 3
)

var (
	ntdll                = syscall.NewLazyDLL("ntdll.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	ntCreateFile         = ntdll.NewProc("NtCreateFile")
	ntStatusToDosError   = ntdll.NewProc("RtlNtStatusToDosError")
	getDriveType         = kernel32.NewProc("GetDriveTypeW")
	getFinalPath         = kernel32.NewProc("GetFinalPathNameByHandleW")
	getVolumeInformation = kernel32.NewProc("GetVolumeInformationByHandleW")
)

func scopeDirectory(name string) (*os.File, error) {
	absolute, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}
	volume := filepath.VolumeName(absolute)
	if len(volume) != winDriveNameBytes {
		return nil, errScopeVolume
	}
	driveRoot, err := syscall.UTF16PtrFromString(volume + string(filepath.Separator))
	if err != nil {
		return nil, err
	}
	drive, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(driveRoot)))
	if drive != winDriveRemovable && drive != winDriveFixed {
		return nil, errScopeVolume
	}
	path, err := syscall.UTF16PtrFromString(absolute)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(path, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), name), nil
}

func scopeProbe(parent *os.File, name string) (*os.File, error) {
	if name == checkoutRoot || !filepath.IsLocal(name) || strings.ContainsAny(name, `/\:`) || strings.TrimRight(name, ". ") != name {
		return nil, ErrPath
	}
	encoded, err := syscall.UTF16FromString(name)
	if err != nil {
		return nil, err
	}
	objectName := ntUnicodeString{length: uint16((len(encoded) - 1) * 2), capacity: uint16(len(encoded) * 2), buffer: &encoded[0]}
	object := ntObjectAttributes{length: uint32(unsafe.Sizeof(ntObjectAttributes{})), root: syscall.Handle(parent.Fd()), name: &objectName}
	var handle syscall.Handle
	var result ntIOStatus
	// one name relative to the held directory, without following a reparse point
	status, _, _ := ntCreateFile.Call(uintptr(unsafe.Pointer(&handle)), ntFileGenericRead,
		uintptr(unsafe.Pointer(&object)), uintptr(unsafe.Pointer(&result)), 0, 0,
		syscall.FILE_SHARE_READ, ntFileOpen, ntSynchronousNonalert|ntOpenReparsePoint, 0, 0)
	runtime.KeepAlive(parent)
	if status != 0 {
		errno, _, _ := ntStatusToDosError.Call(status)
		return nil, fmt.Errorf("open checkout entry: %w", syscall.Errno(errno))
	}
	return os.NewFile(uintptr(handle), name), nil
}

func scopeListHandle(probe *os.File) (*os.File, error) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return nil, err
	}
	var duplicate syscall.Handle
	err = syscall.DuplicateHandle(process, syscall.Handle(probe.Fd()), process, &duplicate, 0, false, syscall.DUPLICATE_SAME_ACCESS)
	runtime.KeepAlive(probe)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(duplicate), probe.Name()), nil
}

func scopeInfo(file *os.File) (os.FileInfo, error) {
	handle := syscall.Handle(file.Fd())
	kind, err := syscall.GetFileType(handle)
	if err != nil {
		return nil, err
	}
	if kind != syscall.FILE_TYPE_DISK {
		return nil, errSourceChanged
	}
	var data syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &data); err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return scopeFileInfo{FileInfo: info, mode: os.ModeSymlink}, nil
	}
	if !info.IsDir() && data.NumberOfLinks != singleLink {
		return scopeFileInfo{FileInfo: info, mode: os.ModeIrregular}, nil
	}
	return info, nil
}

func confirmLocalNTFS(handle syscall.Handle) error {
	name := make([]uint16, windowsPathCapacity)
	length, _, err := getFinalPath.Call(uintptr(handle), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), volumeNameGUID)
	if length == 0 {
		return err
	}
	if length >= uintptr(len(name)) || !strings.HasPrefix(syscall.UTF16ToString(name[:length]), volumeGUIDPrefix) {
		return errScopeVolume
	}
	var system [fileSystemCapacity]uint16
	ok, _, err := getVolumeInformation.Call(uintptr(handle), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&system[0])), uintptr(len(system)))
	if ok == 0 {
		return err
	}
	if syscall.UTF16ToString(system[:]) != ntfsName {
		return fmt.Errorf("%w: not NTFS", errScopeVolume)
	}
	return nil
}
