// Project: Tribunal contributors
// Author: Indrit Zeqiri

package semver

import (
	"cmp"
	"strings"
)

func Compare(a, b Version) int {
	for i := range componentCount {
		if order := compareNumber(a.core[i], b.core[i]); order != 0 {
			return order
		}
	}
	if a.prerelease == empty || b.prerelease == empty {
		return strings.Compare(b.prerelease, a.prerelease)
	}
	return comparePrerelease(a.prerelease, b.prerelease)
}

func compareNumber(a, b string) int {
	if order := cmp.Compare(len(a), len(b)); order != 0 {
		return order
	}
	return strings.Compare(a, b)
}

func comparePrerelease(a, b string) int {
	for {
		left, restA, moreA := strings.Cut(a, componentSeparator)
		right, restB, moreB := strings.Cut(b, componentSeparator)
		if order := compareIdentifier(left, right); order != 0 {
			return order
		}
		switch {
		case moreA && moreB:
			a, b = restA, restB
		case moreA:
			return 1
		case moreB:
			return -1
		default:
			return 0
		}
	}
}

func compareIdentifier(a, b string) int {
	numericA, numericB := numeric(a), numeric(b)
	switch {
	case numericA && numericB:
		return compareNumber(a, b)
	case numericA:
		return -1
	case numericB:
		return 1
	default:
		return strings.Compare(a, b)
	}
}
