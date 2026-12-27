// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gomod

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ilstarno/tribunal/internal/deps"
)

const (
	manifest = "go.mod"
	maxSize  = 1 << 20
	maxItems = 4096

	moduleDirective    = "module"
	goDirective        = "go"
	toolchainDirective = "toolchain"
	requireDirective   = "require"
	openBlock          = "("
	closeBlock         = ")"
	commentMarker      = "//"
	indirectMarker     = "indirect"
	indirectReason     = "indirect;"
)

var (
	ErrManifest    = errors.New("invalid go.mod inventory input")
	ErrUnsupported = errors.New("unsupported go.mod inventory syntax")
	ErrLimit       = errors.New("go.mod inventory limit exceeded")

	pathSyntax      = regexp.MustCompile(`^[A-Za-z0-9][-A-Za-z0-9._~]*(/[-A-Za-z0-9._~]+)*$`)
	versionSyntax   = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+incompatible)?$`)
	goSyntax        = regexp.MustCompile(`^1\.[0-9]+(\.[0-9]+|((rc|beta)[0-9]+))?$`)
	toolchainSyntax = regexp.MustCompile(`^(default|go1\.[0-9]+(\.[0-9]+|((rc|beta)[0-9]+))?)$`)
)

func Read(in io.Reader) ([]deps.Dependency, error) {
	manifest, err := ReadManifest(in)
	return manifest.Direct, err
}

func ReadManifest(in io.Reader) (Manifest, error) {
	data, err := io.ReadAll(io.LimitReader(in, maxSize+1))
	if err != nil {
		return Manifest{}, fmt.Errorf("read go.mod: %w", err)
	}
	if len(data) > maxSize {
		return Manifest{}, ErrLimit
	}
	if !utf8.Valid(data) {
		return Manifest{}, ErrManifest
	}
	s := manifestState{
		directives: make(map[string]bool),
		seen:       make(map[string]bool),
		found:      make([]deps.Dependency, 0),
	}
	scan := bufio.NewScanner(bytes.NewReader(data))
	scan.Buffer(nil, maxSize+1)
	for line := 1; scan.Scan(); line++ {
		if err := s.readLine(scan.Text()); err != nil {
			return Manifest{}, fmt.Errorf("go.mod line %d: %w", line, err)
		}
	}
	if err := scan.Err(); err != nil {
		return Manifest{}, fmt.Errorf("read go.mod: %w", err)
	}
	if s.inBlock || !s.directives[moduleDirective] {
		return Manifest{}, ErrManifest
	}
	return Manifest{GoVersion: s.goVersion, Toolchain: s.toolchain, Direct: s.found, Indirect: s.indirect}, nil
}

type manifestState struct {
	inBlock    bool
	directives map[string]bool
	seen       map[string]bool
	found      []deps.Dependency
	goVersion  string
	toolchain  string
	indirect   int
}

func (s *manifestState) readLine(line string) error {
	data, comment, _ := strings.Cut(line, commentMarker)
	fields := strings.FieldsFunc(data, func(r rune) bool { return r == ' ' || r == '\t' })
	if strings.ContainsAny(data, "\x00\r\v\f") {
		return ErrManifest
	}
	if len(fields) == 0 {
		return nil
	}
	if s.inBlock {
		if len(fields) == 1 && fields[0] == closeBlock {
			s.inBlock = false
			return nil
		}
		return s.require(fields, comment)
	}
	switch fields[0] {
	case moduleDirective, goDirective, toolchainDirective:
		return s.metadata(fields)
	case requireDirective:
		if len(fields) == 2 && fields[1] == openBlock {
			s.inBlock = true
			return nil
		}
		return s.require(fields[1:], comment)
	default:
		return ErrUnsupported
	}
}

func (s *manifestState) metadata(fields []string) error {
	name := fields[0]
	if len(fields) != 2 || s.directives[name] {
		return ErrManifest
	}
	value := fields[1]
	var valid bool
	switch name {
	case moduleDirective:
		valid = validPath(value)
	case goDirective:
		valid = goSyntax.MatchString(value)
	case toolchainDirective:
		valid = toolchainSyntax.MatchString(value)
	}
	if !valid {
		return ErrUnsupported
	}
	s.directives[name] = true
	switch name {
	case goDirective:
		s.goVersion = value
	case toolchainDirective:
		s.toolchain = value
	}
	return nil
}

func validPath(path string) bool {
	if !pathSyntax.MatchString(path) {
		return false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "." || part == ".." || strings.HasSuffix(part, ".") {
			return false
		}
	}
	return true
}

func (s *manifestState) require(fields []string, comment string) error {
	if len(fields) != 2 {
		return ErrManifest
	}
	path, version := fields[0], fields[1]
	if !validPath(path) || !versionSyntax.MatchString(version) {
		return ErrUnsupported
	}
	if s.seen[path] {
		return ErrManifest
	}
	if len(s.seen) == maxItems {
		return ErrLimit
	}
	s.seen[path] = true
	commentFields := strings.Fields(comment)
	if len(commentFields) == 1 && commentFields[0] == indirectMarker ||
		len(commentFields) > 1 && commentFields[0] == indirectReason {
		s.indirect++
		return nil
	}
	s.found = append(s.found, deps.Dependency{
		Ecosystem: deps.Go, Name: path, Version: version, Locator: manifest, Evidence: deps.Declared,
	})
	return nil
}
