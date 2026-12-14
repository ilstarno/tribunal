// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "github.com/ilstarno/tribunal/internal/deps/semver"

type semverInterval struct {
	lower          semver.Version
	upper          semver.Version
	end            semverBound
	unboundedStart bool
}

func (i semverInterval) contains(version semver.Version) bool {
	if !i.unboundedStart && semver.Compare(version, i.lower) < 0 {
		return false
	}
	switch i.end {
	case semverOpen:
		return true
	case semverFixed, semverLimit:
		return semver.Compare(version, i.upper) < 0
	case semverLastAffected:
		return semver.Compare(version, i.upper) <= 0
	default:
		return false
	}
}
