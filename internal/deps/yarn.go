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

	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	yarnHeader     = "# yarn lockfile v1"
	yarnMaxBytes   = 8 << 20
	yarnMaxLine    = 16 << 10
	yarnMaxEntries = 50_000
	yarnMaxName    = 214
	yarnComment    = "#"
	yarnSectionEnd = ":"
	yarnRegistry   = "registry.yarnpkg.com"
	npmRegistry    = "registry.npmjs.org"
)

var (
	ErrYarnLock    = errors.New("invalid or unsupported Yarn Classic lockfile")
	ErrYarnLimit   = errors.New("Yarn Classic lockfile exceeds limits")
	yarnName       = regexp.MustCompile(`^(?:@[a-z0-9][a-z0-9._~-]*/)?[a-z0-9][a-z0-9._~-]*$`)
	yarnConstraint = regexp.MustCompile(`^[a-zA-Z0-9.*+^~<>=|_ -]+$`)
)

func ReadYarn(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, yarnMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Yarn lock: %w", err)
	}
	if len(raw) > yarnMaxBytes {
		return nil, ErrYarnLimit
	}
	if !utf8.Valid(raw) || bytes.IndexAny(raw, "\x00\t") >= 0 {
		return nil, ErrYarnLock
	}
	state := yarnLock{rows: []Dependency{}, selectors: make(map[string]bool)}
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(nil, yarnMaxLine)
	for scanner.Scan() {
		if err := state.line(scanner.Text()); err != nil {
			return nil, err
		}
	}
	if scanner.Err() != nil {
		return nil, ErrYarnLimit
	}
	if !state.header {
		return nil, ErrYarnLock
	}
	if err := state.finish(); err != nil {
		return nil, err
	}
	slices.SortFunc(state.rows, func(a, b Dependency) int {
		return strings.Compare(a.Locator, b.Locator)
	})
	return state.rows, nil
}

func yarnPackageName(value string) bool {
	return len(value) <= yarnMaxName && yarnName.MatchString(value)
}

func yarnVersion(value string) bool {
	_, ok := semver.Parse(value)
	return ok
}
