// Project: Tribunal contributors
// Author: Indrit Zeqiri

package semver

import "strings"

const (
	maxVersionBytes     = 256
	componentSeparator  = "."
	prereleaseSeparator = "-"
	buildSeparator      = "+"
	empty               = ""
	zero                = '0'
	nine                = '9'
)

func Parse(input string) (Version, bool) {
	if len(input) == 0 || len(input) > maxVersionBytes {
		return Version{}, false
	}
	core, metadata, hasMetadata := strings.Cut(input, buildSeparator)
	if hasMetadata && !validIdentifiers(metadata, false) {
		return Version{}, false
	}
	core, prerelease, hasPrerelease := strings.Cut(core, prereleaseSeparator)
	if hasPrerelease && !validIdentifiers(prerelease, true) {
		return Version{}, false
	}
	result := Version{prerelease: prerelease}
	count := 0
	for identifier := range strings.SplitSeq(core, componentSeparator) {
		if count == componentCount || !numeric(identifier) || leadingZero(identifier) {
			return Version{}, false
		}
		result.core[count] = identifier
		count++
	}
	if count != componentCount {
		return Version{}, false
	}
	return result, true
}

func validIdentifiers(part string, forbidNumericLeadingZero bool) bool {
	for identifier := range strings.SplitSeq(part, componentSeparator) {
		if identifier == empty || forbidNumericLeadingZero && numeric(identifier) && leadingZero(identifier) {
			return false
		}
		for i := range len(identifier) {
			b := identifier[i]
			if !digit(b) && !letter(b) && b != '-' {
				return false
			}
		}
	}
	return true
}

func leadingZero(value string) bool {
	return len(value) > 1 && value[0] == zero
}

func numeric(value string) bool {
	if value == empty {
		return false
	}
	for i := range len(value) {
		if !digit(value[i]) {
			return false
		}
	}
	return true
}

func digit(b byte) bool {
	return b >= zero && b <= nine
}

func letter(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}
