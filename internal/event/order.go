// Project: Tribunal contributors
// Author: Indrit Zeqiri

package event

import (
	"cmp"
	"strings"
)

const MaxFindings = 1024

func CompareFindings(a, b Finding) int {
	if byPath := strings.Compare(a.Path, b.Path); byPath != 0 {
		return byPath
	}
	if byLine := cmp.Compare(a.Line, b.Line); byLine != 0 {
		return byLine
	}
	return strings.Compare(a.Rule, b.Rule)
}
