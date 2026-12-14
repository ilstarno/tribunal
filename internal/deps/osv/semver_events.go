// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"errors"
	"fmt"

	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	semverStartSentinel   = "0"
	maxSemverEvents       = 4096
	maxSemverVersionBytes = 256
)

var (
	errSemverMalformed   = errors.New("malformed OSV SEMVER events")
	errSemverUnsupported = errors.New("unsupported OSV SEMVER events")
)

type semverEvent struct {
	Introduced   *string `json:"introduced"`
	Fixed        *string `json:"fixed"`
	LastAffected *string `json:"last_affected"`
	Limit        *string `json:"limit"`
}

type semverBound uint8

const (
	semverOpen semverBound = iota
	semverIntroduced
	semverFixed
	semverLastAffected
	semverLimit
)

func (e semverEvent) value() (semverBound, string, error) {
	kind := semverOpen
	var result string
	for _, field := range [...]struct {
		kind  semverBound
		value *string
	}{
		{semverIntroduced, e.Introduced},
		{semverFixed, e.Fixed},
		{semverLastAffected, e.LastAffected},
		{semverLimit, e.Limit},
	} {
		if field.value == nil {
			continue
		}
		if kind != semverOpen || *field.value == "" {
			return semverOpen, "", errSemverMalformed
		}
		kind, result = field.kind, *field.value
	}
	if kind == semverOpen {
		return semverOpen, "", errSemverMalformed
	}
	if len(result) > maxSemverVersionBytes {
		return semverOpen, "", errSemverUnsupported
	}
	return kind, result, nil
}

func readSemverIntervals(events []semverEvent) ([]semverInterval, error) {
	if len(events) == 0 {
		return nil, errSemverMalformed
	}
	if len(events) > maxSemverEvents {
		return nil, errSemverUnsupported
	}
	ordered := make([]parsedSemverEvent, 0, len(events))
	var limits semverLimits
	for position, event := range events {
		current, err := event.parse()
		if err != nil {
			return nil, fmt.Errorf("OSV SEMVER event %d: %w", position+1, err)
		}
		current.position = position + 1
		if current.kind == semverLimit {
			limits.add(current)
			continue
		}
		if err := validateSemverOrder(ordered, current); err != nil {
			return nil, fmt.Errorf("OSV SEMVER event %d: %w", current.position, err)
		}
		ordered = append(ordered, current)
	}
	if len(ordered) == 0 {
		return nil, errSemverMalformed
	}
	var builder semverRangeBuilder
	for _, current := range ordered {
		if err := builder.add(current); err != nil {
			return nil, fmt.Errorf("OSV SEMVER event %d: %w", current.position, err)
		}
	}
	if builder.pending {
		builder.intervals = append(builder.intervals, builder.current)
	}
	return limits.apply(builder.intervals), nil
}

func validateSemverOrder(ordered []parsedSemverEvent, current parsedSemverEvent) error {
	if len(ordered) == 0 {
		return nil
	}
	if current.sentinel {
		if ordered[0].sentinel {
			return fmt.Errorf("repeated start sentinel: %w", errSemverMalformed)
		}
		return fmt.Errorf("out of order: %w", errSemverUnsupported)
	}
	previous := ordered[len(ordered)-1]
	if !previous.sentinel && semver.Compare(current.version, previous.version) < 0 {
		return fmt.Errorf("out of order: %w", errSemverUnsupported)
	}
	return nil
}

type parsedSemverEvent struct {
	kind     semverBound
	version  semver.Version
	sentinel bool
	position int
}

type semverRangeBuilder struct {
	intervals  []semverInterval
	current    semverInterval
	closeStyle semverBound
	pending    bool
}

func (e semverEvent) parse() (parsedSemverEvent, error) {
	kind, raw, err := e.value()
	if err != nil {
		return parsedSemverEvent{}, err
	}
	if kind == semverLimit && raw == semverInfinity {
		return parsedSemverEvent{kind: kind, sentinel: true}, nil
	}
	if raw == semverStartSentinel {
		if kind != semverIntroduced {
			return parsedSemverEvent{}, errSemverMalformed
		}
		return parsedSemverEvent{kind: kind, sentinel: true}, nil
	}
	version, ok := semver.Parse(raw)
	if !ok {
		return parsedSemverEvent{}, errSemverMalformed
	}
	return parsedSemverEvent{kind: kind, version: version}, nil
}

func (b *semverRangeBuilder) add(event parsedSemverEvent) error {
	if event.kind == semverIntroduced {
		return b.start(event.version, event.sentinel)
	}
	return b.end(event.version, event.kind)
}

func (b *semverRangeBuilder) start(version semver.Version, sentinel bool) error {
	if b.pending {
		return errSemverMalformed
	}
	if count := len(b.intervals); count > 0 {
		previous := b.intervals[count-1]
		order := semver.Compare(version, previous.upper)
		if order == 0 && previous.end == semverLastAffected {
			return errSemverMalformed
		}
	}
	b.current = semverInterval{lower: version, unboundedStart: sentinel}
	b.pending = true
	return nil
}

func (b *semverRangeBuilder) end(version semver.Version, kind semverBound) error {
	if !b.pending || b.closeStyle != semverOpen && b.closeStyle != kind {
		return errSemverMalformed
	}
	if !b.current.unboundedStart {
		order := semver.Compare(version, b.current.lower)
		if order == 0 && kind == semverFixed {
			return errSemverMalformed
		}
	}
	b.closeStyle = kind
	b.current.upper, b.current.end = version, kind
	b.intervals = append(b.intervals, b.current)
	b.pending = false
	return nil
}
