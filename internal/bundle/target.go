// Project: Tribunal contributors
// Author: Indrit Zeqiri

package bundle

import "errors"

const (
	linuxAMD64     Target = "linux-amd64"
	linuxARM64     Target = "linux-arm64"
	macosAMD64     Target = "macos-amd64"
	macosARM64     Target = "macos-arm64"
	windowsAMD64   Target = "windows-amd64"
	windowsARM64   Target = "windows-arm64"
	baseExecutable        = "tribunal"
	windowsSuffix         = ".exe"
	archiveSuffix         = ".tar.gz"
	archivePrefix         = "tribunal-"
)

var errTarget = errors.New("unsupported release target")

type Target string

func ParseTarget(value string) (Target, error) {
	target := Target(value)
	switch target {
	case linuxAMD64, linuxARM64, macosAMD64, macosARM64, windowsAMD64, windowsARM64:
		return target, nil
	default:
		return "", errTarget
	}
}

func (t Target) executable() string {
	if t == windowsAMD64 || t == windowsARM64 {
		return baseExecutable + windowsSuffix
	}
	return baseExecutable
}

func (t Target) Archive() string { return archivePrefix + string(t) + archiveSuffix }
