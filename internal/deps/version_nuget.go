// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"strconv"
	"strings"
)

const (
	nugetSeparator        = "."
	nugetPrerelease       = "-"
	nugetBuild            = "+"
	nugetZero             = "0"
	nugetVersionMaxBytes  = 256
	nugetVersionMaxParts  = 4
	nugetVersionBaseParts = 3
	nugetVersionBase      = 10
	nugetVersionPartBits  = 31
)

// NuGetVersion builds a package identity key, not a version range
func NuGetVersion(value string) (string, bool) {
	if len(value) > nugetVersionMaxBytes {
		return "", false
	}
	core, build, hasBuild := strings.Cut(value, nugetBuild)
	if hasBuild && !nugetLabels(build, false) {
		return "", false
	}
	core, release, hasRelease := strings.Cut(core, nugetPrerelease)
	if hasRelease && !nugetLabels(release, true) {
		return "", false
	}
	parts := strings.Split(core, nugetSeparator)
	if len(parts) > nugetVersionMaxParts {
		return "", false
	}
	var canonical [nugetVersionMaxParts]string
	for i := range canonical {
		canonical[i] = nugetZero
		if i >= len(parts) {
			continue
		}
		if !nugetDigits(parts[i]) {
			return "", false
		}
		n, err := strconv.ParseUint(parts[i], nugetVersionBase, nugetVersionPartBits)
		if err != nil {
			return "", false
		}
		canonical[i] = strconv.FormatUint(n, nugetVersionBase)
	}
	limit := nugetVersionMaxParts
	if canonical[limit-1] == nugetZero {
		limit = nugetVersionBaseParts
	}
	key := strings.Join(canonical[:limit], nugetSeparator)
	if hasRelease {
		key += nugetPrerelease + strings.ToLower(release)
	}
	return key, true
}

func nugetDigits(value string) bool {
	if len(value) == 0 {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func nugetLabels(value string, prerelease bool) bool {
	for _, part := range strings.Split(value, nugetSeparator) {
		if len(part) == 0 || prerelease && len(part) > 1 && strings.HasPrefix(part, nugetZero) && nugetDigits(part) {
			return false
		}
		for _, r := range part {
			if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '-') {
				return false
			}
		}
	}
	return true
}
