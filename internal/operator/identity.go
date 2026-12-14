// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
)

const maxExecutableBytes = 256 << 20

var errExecutable = errors.New("expected a bounded regular executable file")

func executableDigest() (string, error) {
	name, err := os.Executable()
	if err != nil {
		return "", err
	}
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > maxExecutableBytes {
		return "", errExecutable
	}
	digest := sha256.New()
	count, err := io.Copy(digest, io.LimitReader(file, maxExecutableBytes+1))
	if err != nil {
		return "", err
	}
	if count != info.Size() {
		return "", errExecutable
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
