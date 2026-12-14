// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"strings"
)

const (
	composerVersionLimit = 256
	composerMajorLimit   = 5
	composerVersionParts = 4
	composerSeparator    = "."
	composerZero         = "0"
	composerVersionV     = 'v'
	composerVersionUpper = 'V'
)

func ComposerVersion(value string) (string, bool) {
	if len(value) == 0 || len(value) > composerVersionLimit {
		return "", false
	}
	if value[0] == composerVersionV || value[0] == composerVersionUpper {
		value = value[1:]
	}
	var result [composerVersionParts]string
	for i := range result {
		result[i] = composerZero
	}
	partIndex := 0
	for part := range strings.SplitSeq(value, composerSeparator) {
		if partIndex == composerVersionParts || len(part) == 0 ||
			(partIndex == 0 && len(part) > composerMajorLimit) || !composerDigits(part) {
			return "", false
		}
		if digits := strings.TrimLeft(part, composerZero); digits != "" {
			result[partIndex] = digits
		}
		partIndex++
	}
	return strings.Join(result[:], composerSeparator), true
}

func composerDigits(value string) bool {
	for i := range len(value) {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}
