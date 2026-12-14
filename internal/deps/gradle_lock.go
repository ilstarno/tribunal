// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "strings"

type gradleLock struct {
	rows        []Dependency
	locators    map[string]struct{}
	memberships map[string]struct{}
	populated   map[string]struct{}
	footer      bool
	terms       int
}

func (l *gradleLock) readLine(line string) error {
	coordinate, config, ok := strings.Cut(line, gradleAssignment)
	if !ok || l.footer {
		return ErrGradleLock
	}
	if coordinate == gradleEmptyKey {
		l.footer = true
		if config == "" {
			return nil
		}
		return l.readConfigurations("", config)
	}
	if len(l.rows) >= gradleMaxRows {
		return ErrGradleLimit
	}
	name, version, ok := gradleIdentity(coordinate)
	if !ok {
		return ErrGradleLock
	}
	if _, exists := l.locators[coordinate]; exists {
		return ErrGradleLock
	}
	if err := l.readConfigurations(name, config); err != nil {
		return err
	}
	l.locators[coordinate] = struct{}{}
	l.rows = append(l.rows, Dependency{
		Ecosystem: Maven, Name: name, Version: version, Locator: coordinate, Evidence: Resolved,
	})
	return nil
}

func (l *gradleLock) readConfigurations(name, value string) error {
	for token := range strings.SplitSeq(value, gradleConfigSeparator) {
		l.terms++
		if l.terms > gradleMaxTerms {
			return ErrGradleLimit
		}
		config := strings.TrimSpace(token)
		if !gradleConfig.MatchString(config) {
			return ErrGradleLock
		}
		if name == "" {
			if _, exists := l.populated[config]; exists {
				return ErrGradleLock
			}
		} else {
			l.populated[config] = struct{}{}
		}
		membership := name + gradleCoordinateSeparator + config
		if _, exists := l.memberships[membership]; exists {
			return ErrGradleLock
		}
		l.memberships[membership] = struct{}{}
	}
	return nil
}

func gradleIdentity(coordinate string) (string, string, bool) {
	group, remainder, foundGroup := strings.Cut(coordinate, gradleCoordinateSeparator)
	artifact, version, foundVersion := strings.Cut(remainder, gradleCoordinateSeparator)
	if !foundGroup || !foundVersion || !gradleValue.MatchString(group) ||
		!gradleValue.MatchString(artifact) || !gradleValue.MatchString(version) ||
		len(group)+len(gradleCoordinateSeparator)+len(artifact) > gradleMaxIdentity || strings.HasPrefix(version, gradleLatestSelector) {
		return "", "", false
	}
	return group + gradleCoordinateSeparator + artifact, version, true
}
