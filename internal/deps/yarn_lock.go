// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "strings"

const (
	yarnFieldIndent       = 2
	yarnChildIndent       = 4
	yarnVersionKey        = "version"
	yarnResolvedKey       = "resolved"
	yarnIntegrityKey      = "integrity"
	yarnDependencyKey     = "dependencies:"
	yarnOptionalKey       = "optionalDependencies:"
	yarnVersionComment    = "# yarn lockfile "
	yarnSelectorSeparator = ","
)

type yarnLock struct {
	rows      []Dependency
	selectors map[string]bool
	entry     yarnEntry
	header    bool
}

type yarnEntry struct {
	name, version, resolved, locator string
	fields                           map[string]bool
	children                         map[string]bool
}

func (l *yarnLock) line(line string) error {
	if line == yarnHeader {
		if l.header || l.entry.name != "" {
			return ErrYarnLock
		}
		l.header = true
		return nil
	}
	if strings.HasPrefix(line, yarnVersionComment) {
		return ErrYarnLock
	}
	if line == "" || strings.HasPrefix(line, yarnComment) {
		return nil
	}
	if !l.header {
		return ErrYarnLock
	}
	trimmed := strings.TrimLeft(line, " ")
	switch len(line) - len(trimmed) {
	case 0:
		return l.start(trimmed)
	case yarnFieldIndent:
		return l.entry.field(trimmed)
	case yarnChildIndent:
		return l.entry.child(trimmed)
	default:
		return ErrYarnLock
	}
}

func (l *yarnLock) start(line string) error {
	if err := l.finish(); err != nil {
		return err
	}
	value, ok := strings.CutSuffix(line, yarnSectionEnd)
	if !ok {
		return ErrYarnLock
	}
	entry := yarnEntry{fields: make(map[string]bool)}
	for {
		token, rest, ok := yarnToken(value)
		if !ok || l.selectors[token] {
			return ErrYarnLock
		}
		if len(l.selectors) == yarnMaxEntries {
			return ErrYarnLimit
		}
		name, ok := yarnSelector(token)
		if !ok || entry.name != "" && entry.name != name {
			return ErrYarnLock
		}
		l.selectors[token] = true
		entry.name = name
		if entry.locator == "" || token < entry.locator {
			entry.locator = token
		}
		if rest == "" {
			break
		}
		value, ok = strings.CutPrefix(rest, yarnSelectorSeparator)
		if !ok {
			return ErrYarnLock
		}
	}
	l.entry = entry
	return nil
}

func (l *yarnLock) finish() error {
	e := l.entry
	if e.name == "" {
		return nil
	}
	if !yarnVersion(e.version) || !yarnRegistryTarball(e.resolved, e.name, e.version) {
		return ErrYarnLock
	}
	l.rows = append(l.rows, Dependency{Ecosystem: NPM, Name: e.name, Version: e.version, Locator: e.locator, Evidence: Resolved})
	return nil
}

func (e *yarnEntry) field(line string) error {
	if e.name == "" {
		return ErrYarnLock
	}
	key, tail, _ := strings.Cut(line, " ")
	if e.fields[key] {
		return ErrYarnLock
	}
	e.fields[key] = true
	e.children = nil
	switch key {
	case yarnDependencyKey, yarnOptionalKey:
		if tail != "" {
			return ErrYarnLock
		}
		e.children = make(map[string]bool)
		return nil
	case yarnVersionKey, yarnResolvedKey, yarnIntegrityKey:
		value, rest, ok := yarnToken(tail)
		if !ok || rest != "" {
			return ErrYarnLock
		}
		switch key {
		case yarnVersionKey:
			e.version = value
		case yarnResolvedKey:
			e.resolved = value
		}
		return nil
	default:
		return ErrYarnLock
	}
}

func (e *yarnEntry) child(line string) error {
	if e.children == nil {
		return ErrYarnLock
	}
	key, tail, ok := yarnToken(line)
	if !ok || !yarnPackageName(key) || e.children[key] {
		return ErrYarnLock
	}
	value, rest, ok := yarnToken(tail)
	if !ok || rest != "" || !yarnConstraint.MatchString(value) {
		return ErrYarnLock
	}
	e.children[key] = true
	return nil
}
