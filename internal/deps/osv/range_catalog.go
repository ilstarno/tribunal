// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"

	"github.com/ilstarno/tribunal/internal/deps"
	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	semverRangeKind     = "SEMVER"
	maxIndexedIntervals = 16_384
	maxIntervalChecks   = 250_000
)

func (entry *listing) indexRanges(kind deps.Ecosystem, ranges []jsontext.Value, item match, evaluate bool, total *int) error {
	if len(ranges) == 0 {
		return nil
	}
	if !evaluate || !semverEcosystem(kind) {
		entry.rangesNotEvaluated = true
		return nil
	}
	for _, raw := range ranges {
		windows, err := decodeSemverRange(raw)
		if errors.Is(err, errSemverUnsupported) {
			entry.rangesNotEvaluated = true
			continue
		}
		if err != nil {
			return errSnapshot
		}
		*total += len(windows)
		if *total > maxIndexedIntervals {
			return errLimits
		}
		for _, window := range windows {
			entry.intervals = append(entry.intervals, rangeMatch{window: window, item: item})
		}
	}
	return nil
}

func decodeSemverRange(raw jsontext.Value) ([]semverInterval, error) {
	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &header); err != nil || !token(header.Type) {
		return nil, errSemverMalformed
	}
	if header.Type != semverRangeKind {
		return nil, errSemverUnsupported
	}
	var scope rangeScope
	if err := json.Unmarshal(raw, &scope, json.RejectUnknownMembers(true)); err != nil {
		return nil, errSemverMalformed
	}
	events, err := decodeSemverEvents(scope.Events)
	if err != nil {
		return nil, err
	}
	return readSemverIntervals(events)
}

func semverEcosystem(kind deps.Ecosystem) bool {
	switch kind {
	case deps.NPM, deps.Cargo:
		return true
	default:
		return false
	}
}

func (entry *listing) rangeMatches(dependency deps.Dependency, exact map[string]match, checks *int) (map[string]match, bool, error) {
	gap := entry.rangesNotEvaluated
	found := make(map[string]match, len(exact))
	for id, item := range exact {
		item.Basis = []matchBasis{listedBasis}
		found[id] = item
	}
	if len(entry.intervals) == 0 {
		return found, gap, nil
	}
	v, ok := semver.Parse(dependency.Version)
	if !ok {
		return found, true, nil
	}
	for _, candidate := range entry.intervals {
		(*checks)++
		if *checks > maxIntervalChecks {
			return nil, false, errLimits
		}
		if !candidate.window.contains(v) {
			continue
		}
		id := candidate.item.ID
		item, seen := found[id]
		if !seen {
			item = candidate.item
			item.Basis = []matchBasis{semverBasis}
		} else if len(item.Basis) == 1 && item.Basis[0] == listedBasis {
			item.Basis = append(item.Basis, semverBasis)
		}
		found[id] = item
	}
	return found, gap, nil
}
