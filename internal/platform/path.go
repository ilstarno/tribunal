// Project: Tribunal contributors
// Author: Indrit Zeqiri

package platform

import (
	"io/fs"
	"path/filepath"
	"strings"
	"unicode"
)

const maxPathBytes = 1024

func ValidPath(path string) bool {
	return ValidCoordinatePath(path) && filepath.IsLocal(path)
}

func ValidCoordinatePath(path string) bool {
	if path == "." || len(path) > maxPathBytes || !fs.ValidPath(path) || strings.ContainsAny(path, "\\:") {
		return false
	}
	return !strings.ContainsFunc(path, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}
