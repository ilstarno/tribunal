// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ignore

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type rule struct {
	expression *regexp.Regexp
	anchored   bool
	directory  bool
	negated    bool
}

func compileRule(raw string) (rule, error) {
	var r rule
	raw, r.negated = strings.CutPrefix(raw, "!")
	raw, r.directory = strings.CutSuffix(raw, "/")
	raw, root := strings.CutPrefix(raw, "/")
	r.anchored = root || strings.Contains(raw, "/")
	if raw == "" || strings.Contains(raw, "//") {
		return rule{}, ErrPattern
	}
	raw = byteRunes(raw)
	var b strings.Builder
	b.WriteByte('^')
	for i := 0; i < len(raw); {
		taken, ok := writeToken(&b, raw, i)
		if !ok {
			return rule{}, ErrPattern
		}
		i += taken
	}
	b.WriteByte('$')
	var err error
	r.expression, err = regexp.Compile(b.String())
	if err != nil {
		return rule{}, ErrPattern
	}
	return r, nil
}

func writeToken(b *strings.Builder, raw string, i int) (int, bool) {
	switch raw[i] {
	case '\\':
		if i+1 == len(raw) || raw[i+1] == '/' {
			return 0, false
		}
		_, width := utf8.DecodeRuneInString(raw[i+1:])
		b.WriteString(regexp.QuoteMeta(raw[i+1 : i+1+width]))
		return 1 + width, true
	case '*':
		return writeStar(b, raw, i), true
	case '?':
		b.WriteString("[^/]")
	case '[':
		return writeClass(b, raw[i+1:])
	default:
		_, width := utf8.DecodeRuneInString(raw[i:])
		b.WriteString(regexp.QuoteMeta(raw[i : i+width]))
		return width, true
	}
	return 1, true
}

func writeStar(b *strings.Builder, raw string, i int) int {
	end := i + 1
	for end < len(raw) && raw[end] == '*' {
		end++
	}
	if end-i == 2 && (i == 0 || raw[i-1] == '/') {
		if end < len(raw) && raw[end] == '/' {
			b.WriteString("(?:[^/]+/)*")
			return end - i + 1
		}
		if i > 0 && end == len(raw) {
			b.WriteString("(?s:.+)")
			return end - i
		}
	}
	b.WriteString("[^/]*")
	return end - i
}

func writeClass(b *strings.Builder, raw string) (int, bool) {
	end := strings.IndexByte(raw, ']')
	if end < 0 {
		return 0, false
	}
	body, negated := strings.CutPrefix(raw[:end], "!")
	if strings.HasPrefix(body, "^") {
		body = body[1:]
		negated = !negated
	}
	if body == "" || strings.ContainsAny(body, "/[\\^") {
		return 0, false
	}
	prefix := "["
	if negated {
		prefix = "[^/"
	}
	class := prefix + body + "]"
	compiled, err := regexp.Compile(class)
	if err != nil || compiled.MatchString("/") {
		return 0, false
	}
	b.WriteString(class)
	return end + 2, true
}
