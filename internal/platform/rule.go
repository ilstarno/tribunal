// Project: Tribunal contributors
// Author: Indrit Zeqiri

package platform

const maxRuleBytes = 128

func ValidRule(rule string) bool {
	if len(rule) == 0 || len(rule) > maxRuleBytes {
		return false
	}
	for _, r := range rule {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.', r == '/', r == ':':
		default:
			return false
		}
	}
	return true
}
