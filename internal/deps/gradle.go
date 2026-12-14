// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	gradleMaxBytes            = 8 << 20
	gradleMaxLine             = 8192
	gradleMaxRows             = 50000
	gradleMaxTerms            = 100000
	gradleComment             = "#"
	gradleAssignment          = "="
	gradleCoordinateSeparator = ":"
	gradleConfigSeparator     = ","
	gradleEmptyKey            = "empty"
	gradleLatestSelector      = "latest."
	gradleMaxIdentity         = 256
	gradleNull                = 0
)

var (
	ErrGradleLock  = errors.New("invalid or unsupported Gradle lock")
	ErrGradleLimit = errors.New("Gradle lock exceeds inventory limits")
	gradleValue    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,255}$`)
	gradleConfig   = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)
)

func ReadGradle(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, gradleMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Gradle lock: %w", err)
	}
	if len(raw) > gradleMaxBytes {
		return nil, ErrGradleLimit
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, gradleNull) >= 0 {
		return nil, ErrGradleLock
	}
	input := bufio.NewScanner(bytes.NewReader(raw))
	input.Buffer(make([]byte, gradleMaxLine), gradleMaxLine)
	state := gradleLock{
		rows:        make([]Dependency, 0),
		locators:    make(map[string]struct{}),
		memberships: make(map[string]struct{}),
		populated:   make(map[string]struct{}),
	}
	for input.Scan() {
		line := strings.TrimSpace(input.Text())
		if line == "" || strings.HasPrefix(line, gradleComment) {
			continue
		}
		if err := state.readLine(line); err != nil {
			return nil, err
		}
	}
	if input.Err() != nil {
		return nil, ErrGradleLimit
	}
	if !state.footer {
		return nil, ErrGradleLock
	}
	slices.SortFunc(state.rows, func(a, b Dependency) int { return strings.Compare(a.Locator, b.Locator) })
	return state.rows, nil
}
