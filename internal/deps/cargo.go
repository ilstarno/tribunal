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
	cargoMaxBytes        = 8 << 20
	cargoMaxPackages     = 50_000
	cargoMaxLine         = 4096
	cargoHeader          = "[[package]]"
	cargoVersionKey      = "version"
	cargoNameKey         = "name"
	cargoSourceKey       = "source"
	cargoChecksumKey     = "checksum"
	cargoDependenciesKey = "dependencies"
	cargoRegistry        = "registry+https://github.com/rust-lang/crates.io-index"
	cargoListOpen        = "["
	cargoListClose       = "]"
	cargoListEmpty       = "[]"
	cargoItemSuffix      = ","
	cargoAssignment      = "="
	cargoComment         = "#"
	cargoVersionThree    = "3"
	cargoVersionFour     = "4"
)

var (
	ErrCargoLock         = errors.New("invalid or unsupported Cargo lock")
	ErrCargoSource       = errors.New("unsupported Cargo package source")
	ErrCargoLimit        = errors.New("Cargo lock exceeds inventory limits")
	cargoNamePattern     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	cargoVersionPattern  = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	cargoChecksumPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
	cargoQuotedPattern   = regexp.MustCompile(`^"([ -!#-\[\]-~]+)"$`)
)

func ReadCargo(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, cargoMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Cargo lock: %w", err)
	}
	if len(raw) > cargoMaxBytes {
		return nil, ErrCargoLimit
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return nil, ErrCargoLock
	}

	input := bufio.NewScanner(bytes.NewReader(raw))
	input.Buffer(make([]byte, cargoMaxLine), cargoMaxLine)
	state := cargoLock{rows: make([]Dependency, 0), seen: make(map[string]struct{})}
	for input.Scan() {
		line := strings.TrimSpace(input.Text())
		if line == "" || strings.HasPrefix(line, cargoComment) {
			continue
		}
		if err := state.readLine(line); err != nil {
			return nil, err
		}
	}
	if input.Err() != nil {
		return nil, ErrCargoLimit
	}
	if !state.version || state.list {
		return nil, ErrCargoLock
	}
	if state.count > 0 {
		if err := state.finishPackage(); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(state.rows, func(a, b Dependency) int { return strings.Compare(a.Locator, b.Locator) })
	return state.rows, nil
}
