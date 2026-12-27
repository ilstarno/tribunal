// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"strings"
	"unicode"
)

func isBlankText(text string) bool {
	return len(strings.TrimSpace(text)) == 0
}

func validText(text string, required bool) bool {
	return len(text) <= maxTextBytes && (!required || !isBlankText(text)) &&
		!strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}
