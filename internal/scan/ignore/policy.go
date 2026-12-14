// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ignore

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode/utf8"
)

const (
	MaxSourceBytes = 64 << 10
	maxLine        = 1024
	maxRules       = 256
)

var (
	ErrLimit   = errors.New("ignore policy exceeds limit")
	ErrPattern = errors.New("unsupported or malformed ignore pattern")
)

type Policy struct {
	rules []rule
}

func Read(git, local io.Reader) (Policy, error) {
	var policy Policy
	for _, source := range [...]struct {
		name   string
		reader io.Reader
	}{{".gitignore", git}, {".contextgraphignore", local}} {
		if source.reader != nil {
			if err := policy.add(source.reader); err != nil {
				return Policy{}, fmt.Errorf("%s: %w", source.name, err)
			}
		}
	}
	return policy, nil
}

func (p Policy) Excludes(relative string, directory bool) bool {
	relative = byteRunes(relative)
	base := path.Base(relative)
	for i := len(p.rules) - 1; i >= 0; i-- {
		r := p.rules[i]
		if r.directory && !directory {
			continue
		}
		subject := base
		if r.anchored {
			subject = relative
		}
		if r.expression.MatchString(subject) {
			return !r.negated
		}
	}
	return false
}

func (p *Policy) add(in io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(in, MaxSourceBytes+1))
	if err != nil {
		return err
	}
	if len(data) > MaxSourceBytes {
		return ErrLimit
	}
	lines := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	line := 0
	for lines.Scan() {
		line++
		raw := lines.Text()
		if len(raw) > maxLine {
			return fmt.Errorf("line %d: %w", line, ErrLimit)
		}
		if !utf8.ValidString(raw) || strings.ContainsAny(raw, "\r\x00") {
			return fmt.Errorf("line %d: %w", line, ErrPattern)
		}
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		raw = trimTrailingSpaces(raw)
		if raw == "" {
			continue
		}
		if len(p.rules) == maxRules {
			return ErrLimit
		}
		r, err := compileRule(raw)
		if err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
		p.rules = append(p.rules, r)
	}
	if lines.Err() != nil {
		return ErrLimit
	}
	return nil
}

func trimTrailingSpaces(pattern string) string {
	for strings.HasSuffix(pattern, " ") {
		end := len(pattern) - 1
		escapes := 0
		for i := end - 1; i >= 0 && pattern[i] == '\\'; i-- {
			escapes++
		}
		if escapes%2 != 0 {
			break
		}
		pattern = pattern[:end]
	}
	return pattern
}

// git wildcards consume bytes, while regexp consumes runes
func byteRunes(value string) string {
	for i := 0; i < len(value); i++ {
		if value[i] < utf8.RuneSelf {
			continue
		}
		var mapped strings.Builder
		mapped.Grow(len(value))
		mapped.WriteString(value[:i])
		for ; i < len(value); i++ {
			mapped.WriteRune(rune(value[i]))
		}
		return mapped.String()
	}
	return value
}
