// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "strings"

type cargoLock struct {
	version bool
	list    bool
	count   int
	fields  map[string]string
	rows    []Dependency
	seen    map[string]struct{}
}

func (l *cargoLock) readLine(line string) error {
	if l.list {
		if line == cargoListClose {
			l.list = false
			return nil
		}
		value, trailing := strings.CutSuffix(line, cargoItemSuffix)
		if !trailing || !validCargoListEntry(cargoQuoted(value)) {
			return ErrCargoLock
		}
		return nil
	}
	if line == cargoHeader {
		return l.startPackage()
	}
	key, value, ok := strings.Cut(line, cargoAssignment)
	if !ok {
		return ErrCargoLock
	}
	key, value = strings.TrimSpace(key), strings.TrimSpace(value)
	if !l.version {
		if key != cargoVersionKey || value != cargoVersionThree && value != cargoVersionFour {
			return ErrCargoLock
		}
		l.version = true
		return nil
	}
	if l.fields == nil {
		return ErrCargoLock
	}
	return l.readField(key, value)
}

func (l *cargoLock) startPackage() error {
	if !l.version {
		return ErrCargoLock
	}
	if l.count > 0 {
		if err := l.finishPackage(); err != nil {
			return err
		}
	}
	l.count++
	if l.count > cargoMaxPackages {
		return ErrCargoLimit
	}
	l.fields = make(map[string]string, 5)
	return nil
}

func (l *cargoLock) readField(key, value string) error {
	if _, exists := l.fields[key]; exists {
		return ErrCargoLock
	}
	switch key {
	case cargoDependenciesKey:
		if value != cargoListOpen && value != cargoListEmpty {
			return ErrCargoLock
		}
		l.list = value == cargoListOpen
	case cargoNameKey, cargoVersionKey, cargoSourceKey, cargoChecksumKey:
		value = cargoQuoted(value)
		if value == "" {
			return ErrCargoLock
		}
	default:
		return ErrCargoLock
	}
	l.fields[key] = value
	return nil
}

func (l *cargoLock) finishPackage() error {
	name, version := l.fields[cargoNameKey], l.fields[cargoVersionKey]
	if !cargoNamePattern.MatchString(name) || !cargoVersionPattern.MatchString(version) {
		return ErrCargoLock
	}
	source, checksum := l.fields[cargoSourceKey], l.fields[cargoChecksumKey]
	if source != "" && source != cargoRegistry {
		return ErrCargoSource
	}
	if source == "" && checksum != "" || source != "" && !cargoChecksumPattern.MatchString(checksum) {
		return ErrCargoLock
	}
	locator := name + "@" + version
	identity := source + ":" + locator
	if _, exists := l.seen[identity]; exists {
		return ErrCargoLock
	}
	l.seen[identity] = struct{}{}
	if source != "" {
		l.rows = append(l.rows, Dependency{Ecosystem: Cargo, Name: name, Version: version, Locator: locator, Evidence: Resolved})
	}
	return nil
}

func cargoQuoted(value string) string {
	match := cargoQuotedPattern.FindStringSubmatch(value)
	if len(match) == 0 {
		return ""
	}
	return match[1]
}

func validCargoListEntry(value string) bool {
	name, rest, hasVersion := strings.Cut(value, " ")
	if !cargoNamePattern.MatchString(name) {
		return false
	}
	if !hasVersion {
		return true
	}
	version, source, hasSource := strings.Cut(rest, " ")
	return cargoVersionPattern.MatchString(version) && (!hasSource || source == "("+cargoRegistry+")")
}
