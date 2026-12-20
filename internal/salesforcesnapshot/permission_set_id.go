// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

import "strings"

const (
	permissionSetPrefix = "0PS"
	baseIDLength        = 15
	canonicalIDLength   = 18
	caseGroupLength     = 5
	caseAlphabet        = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
)

func validPermissionSetID(id string) bool {
	if len(id) != canonicalIDLength || !strings.HasPrefix(id, permissionSetPrefix) {
		return false
	}
	for offset := range baseIDLength / caseGroupLength {
		start := offset * caseGroupLength
		var mask byte
		for index := range caseGroupLength {
			char := id[start+index]
			switch {
			case char >= 'A' && char <= 'Z':
				mask |= 1 << index
			case char >= '0' && char <= '9', char >= 'a' && char <= 'z':
			default:
				return false
			}
		}
		if id[baseIDLength+offset] != caseAlphabet[mask] {
			return false
		}
	}
	return true
}
