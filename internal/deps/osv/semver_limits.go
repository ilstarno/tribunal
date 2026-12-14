// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "github.com/ilstarno/tribunal/internal/deps/semver"

const semverInfinity = "*"

type semverLimits struct {
	maximum  semver.Version
	finite   bool
	infinite bool
}

func (l *semverLimits) add(event parsedSemverEvent) {
	if event.sentinel {
		l.infinite = true
		return
	}
	if !l.finite || semver.Compare(event.version, l.maximum) > 0 {
		l.maximum = event.version
		l.finite = true
	}
}

func (l semverLimits) apply(intervals []semverInterval) []semverInterval {
	if l.infinite || !l.finite {
		return intervals
	}

	// any exclusive limit matches if and only if the highest limit matches
	out := intervals[:0]
	for _, interval := range intervals {
		if !interval.unboundedStart && semver.Compare(interval.lower, l.maximum) >= 0 {
			continue
		}
		if interval.end == semverOpen || semver.Compare(interval.upper, l.maximum) >= 0 {
			interval.upper = l.maximum
			interval.end = semverLimit
		}
		out = append(out, interval)
	}
	return out
}
