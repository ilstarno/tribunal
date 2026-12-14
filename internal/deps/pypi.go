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
	"strings"
	"unicode/utf8"
)

const (
	pypiLocator       = "requirements.txt"
	pypiMaxBytes      = 1 << 20
	pypiMaxLine       = 4096
	pypiMaxEntries    = 4096
	pypiExact         = "=="
	pypiSpace         = " \t"
	pypiComment       = '#'
	pypiContinuation  = "\\"
	pypiBOM           = "\xef\xbb\xbf"
	pypiEncodingLines = 2
)

var (
	ErrPyPIInvalid     = errors.New("invalid Python requirements inventory")
	ErrPyPIUnsupported = errors.New("unsupported Python requirement; expected a simple exact pin")
	ErrPyPILimit       = errors.New("Python requirements inventory exceeds limits")

	pypiEncodingCookie = regexp.MustCompile(`^[ \t]*#.*coding[:=][ \t]*[-_.a-zA-Z0-9]+`)
)

func ReadPyPI(in io.Reader) ([]Dependency, error) {
	data, err := io.ReadAll(io.LimitReader(in, pypiMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Python requirements: %w", err)
	}
	if len(data) > pypiMaxBytes {
		return nil, ErrPyPILimit
	}
	if !utf8.Valid(data) {
		return nil, ErrPyPIInvalid
	}
	lines := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, []byte(pypiBOM))))
	lines.Buffer(nil, pypiMaxBytes+1)
	found := make([]Dependency, 0)
	seen := make(map[string]bool)
	for line := 1; lines.Scan(); line++ {
		item, emit, err := readPyPILine(lines.Text(), line)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", pypiLocator, line, err)
		}
		if !emit {
			continue
		}
		if seen[item.Name] {
			return nil, fmt.Errorf("%s line %d: %w: duplicate project name", pypiLocator, line, ErrPyPIInvalid)
		}
		if len(found) == pypiMaxEntries {
			return nil, ErrPyPILimit
		}
		seen[item.Name] = true
		found = append(found, item)
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read Python requirements: %w", err)
	}
	return found, nil
}

func readPyPILine(raw string, line int) (Dependency, bool, error) {
	if len(raw) > pypiMaxLine {
		return Dependency{}, false, ErrPyPILimit
	}
	if strings.ContainsAny(raw, "\x00\r\v\f") {
		return Dependency{}, false, ErrPyPIInvalid
	}
	if strings.HasSuffix(strings.TrimRight(raw, pypiSpace), pypiContinuation) ||
		line <= pypiEncodingLines && pypiEncodingCookie.MatchString(raw) {
		return Dependency{}, false, ErrPyPIUnsupported
	}
	raw = strings.Trim(stripPyPIComment(raw), pypiSpace)
	if raw == "" {
		return Dependency{}, false, nil
	}
	name, version, exact := strings.Cut(raw, pypiExact)
	if !exact {
		return Dependency{}, false, ErrPyPIUnsupported
	}
	normalized, ok := PyPIName(strings.Trim(name, pypiSpace))
	if !ok {
		return Dependency{}, false, ErrPyPIUnsupported
	}
	version = strings.Trim(version, pypiSpace)
	if _, ok := PyPIVersion(version); !ok {
		return Dependency{}, false, ErrPyPIUnsupported
	}
	return Dependency{Ecosystem: PyPI, Name: normalized, Version: version, Locator: pypiLocator, Evidence: Declared}, true, nil
}

func stripPyPIComment(raw string) string {
	for i := range len(raw) {
		if raw[i] == pypiComment && (i == 0 || raw[i-1] == ' ' || raw[i-1] == '\t') {
			return raw[:i]
		}
	}
	return raw
}
