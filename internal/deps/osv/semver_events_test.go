// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	semverTestOne   = "1.0.0"
	semverTestTwo   = "2.0.0"
	semverTestThree = "3.0.0"
)

func TestOSVSemverIntervals(t *testing.T) {
	zero, one, two, three := semverStartSentinel, semverTestOne, semverTestTwo, semverTestThree
	for _, fixture := range []struct {
		name    string
		events  []semverEvent
		matches []string
		misses  []string
	}{
		{"fixed and reopened", []semverEvent{{Introduced: &zero}, {Fixed: &one}, {Introduced: &two}, {Fixed: &three}}, []string{"0.0.0-early", "0.9.9", "2.0.0", "3.0.0-rc.1"}, []string{"1.0.0", "2.0.0-rc.1", "3.0.0"}},
		{"inclusive point", []semverEvent{{Introduced: &two}, {LastAffected: &two}}, []string{"2.0.0+build"}, []string{"2.0.0-rc.1", "2.0.1"}},
		{"open end", []semverEvent{{Introduced: &three}}, []string{"3.0.0", "99.0.0"}, []string{"3.0.0-rc.1"}},
		{"adjacent exclusive", []semverEvent{{Introduced: &one}, {Fixed: &two}, {Introduced: &two}, {Fixed: &three}}, []string{"1.0.0", "2.0.0"}, []string{"3.0.0"}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			intervals, err := readSemverIntervals(fixture.events)
			if err != nil {
				t.Fatal(err)
			}
			for _, raw := range fixture.matches {
				if !matchesAnySemver(t, intervals, raw) {
					t.Errorf("missed %s", raw)
				}
			}
			for _, raw := range fixture.misses {
				if matchesAnySemver(t, intervals, raw) {
					t.Errorf("unexpected match %s", raw)
				}
			}
		})
	}
}

func TestOSVSemverRejectsUnsafeEvents(t *testing.T) {
	zero, one, two, three := semverStartSentinel, semverTestOne, semverTestTwo, semverTestThree
	invalid := "v1.2.3"
	long := strings.Repeat("1", maxSemverVersionBytes+1)
	for _, fixture := range []struct {
		name   string
		events []semverEvent
		want   error
	}{
		{"empty", nil, errSemverMalformed},
		{"empty member", []semverEvent{{}}, errSemverMalformed},
		{"multiple members", []semverEvent{{Introduced: &one, Fixed: &two}}, errSemverMalformed},
		{"missing opening", []semverEvent{{Fixed: &one}}, errSemverMalformed},
		{"empty exclusive", []semverEvent{{Introduced: &one}, {Fixed: &one}}, errSemverMalformed},
		{"overlapping introductions", []semverEvent{{Introduced: &one}, {Introduced: &two}}, errSemverMalformed},
		{"overlapping inclusive", []semverEvent{{Introduced: &one}, {LastAffected: &two}, {Introduced: &two}}, errSemverMalformed},
		{"mixed ending styles", []semverEvent{{Introduced: &zero}, {Fixed: &one}, {Introduced: &two}, {LastAffected: &three}}, errSemverMalformed},
		{"out-of-order sentinel", []semverEvent{{Fixed: &two}, {Introduced: &zero}}, errSemverUnsupported},
		{"repeated sentinel", []semverEvent{{Introduced: &zero}, {Fixed: &two}, {Introduced: &zero}}, errSemverMalformed},
		{"zero closure", []semverEvent{{Introduced: &zero}, {Fixed: &zero}}, errSemverMalformed},
		{"invalid precedence token", []semverEvent{{Introduced: &invalid}}, errSemverMalformed},
		{"out of order", []semverEvent{{Fixed: &two}, {Introduced: &one}}, errSemverUnsupported},
		{"event bound", make([]semverEvent, maxSemverEvents+1), errSemverUnsupported},
		{"version bound", []semverEvent{{Introduced: &long}}, errSemverUnsupported},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			got, err := readSemverIntervals(fixture.events)
			if !errors.Is(err, fixture.want) || got != nil {
				t.Fatalf("got %v, %v; want %v", got, err, fixture.want)
			}
		})
	}
}

func matchesAnySemver(t *testing.T, intervals []semverInterval, raw string) bool {
	t.Helper()
	version, ok := semver.Parse(raw)
	if !ok {
		t.Fatalf("bad test SemVer: %s", raw)
	}
	for _, interval := range intervals {
		if interval.contains(version) {
			return true
		}
	}
	return false
}

func FuzzSemverRange(f *testing.F) {
	f.Add(`{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.0"}]}`)
	f.Add(`{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"last_affected":"1.0.0"}]}`)
	f.Add(`{"type":"SEMVER","events":[{"limit":"1.0.0"},{"introduced":"1.0.0"}]}`)
	f.Add(`{"type":"SEMVER","events":[{"limit":"1.0.0"},{"introduced":"0"},{"limit":"*"}]}`)
	f.Add(`{"type":"GIT","events":[{"introduced":"0"}]}`)
	f.Add(`{"type":"SEMVER","events":[{"introduced":"0","fixed":null}]}`)
	f.Fuzz(func(t *testing.T, input string) {
		windows, err := decodeSemverRange(jsontext.Value(input))
		if err != nil && len(windows) > 0 {
			t.Fatal("partial intervals on error")
		}
		for _, window := range windows {
			if !window.unboundedStart && !window.contains(window.lower) {
				t.Fatal("compiled interval excludes its introduction")
			}
		}
	})
}

func TestOSVSemverLimits(t *testing.T) {
	zero, one, two, three, infinity := semverStartSentinel, semverTestOne, semverTestTwo, semverTestThree, semverInfinity
	invalid := "v2.0.0"
	for _, tc := range []struct {
		name    string
		events  []semverEvent
		matches []string
		misses  []string
		want    error
	}{
		{"multiple limits", []semverEvent{{Limit: &three}, {Introduced: &one}, {Limit: &two}}, []string{"2.5.0", "3.0.0-rc.1"}, []string{"0.9.9", "3.0.0"}, nil},
		{"unbounded sentinel after a limit", []semverEvent{{Limit: &two}, {Introduced: &zero}}, []string{"0.0.0-rc.1"}, []string{"2.0.0+build"}, nil},
		{"infinity wins", []semverEvent{{Limit: &infinity}, {Limit: &one}, {Introduced: &two}}, []string{"9.0.0"}, []string{"1.0.0"}, nil},
		{"last affected tie is exclusive", []semverEvent{{Introduced: &one}, {LastAffected: &two}, {Limit: &two}}, []string{"1.9.9"}, []string{"2.0.0"}, nil},
		{"earlier fix wins", []semverEvent{{Limit: &three}, {Introduced: &one}, {Fixed: &two}}, []string{"1.5.0"}, []string{"2.0.0"}, nil},
		{"fully clipped", []semverEvent{{Limit: &one}, {Introduced: &one}, {LastAffected: &two}}, nil, []string{"1.0.0", "2.0.0"}, nil},
		{"invalid bound after infinity", []semverEvent{{Limit: &infinity}, {Introduced: &zero}, {Limit: &invalid}}, nil, nil, errSemverMalformed},
		{"limit without introduction", []semverEvent{{Limit: &one}}, nil, nil, errSemverMalformed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			windows, err := readSemverIntervals(tc.events)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v; want %v", err, tc.want)
			}
			for _, raw := range tc.matches {
				if !matchesAnySemver(t, windows, raw) {
					t.Errorf("missed %s", raw)
				}
			}
			for _, raw := range tc.misses {
				if matchesAnySemver(t, windows, raw) {
					t.Errorf("unexpected match %s", raw)
				}
			}
		})
	}
}
