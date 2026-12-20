// Project: Tribunal contributors
// Author: Indrit Zeqiri

package nginxsnapshot

const maxTokenBytes = 512

type lexer struct {
	source string
	offset int
}

func (l *lexer) next() token {
	l.skipWhitespaceAndComments()
	start := l.offset
	if start >= len(l.source) {
		return token{kind: eof}
	}
	switch l.source[l.offset] {
	case '{':
		l.offset++
		return token{kind: blockOpen}
	case '}':
		l.offset++
		return token{kind: blockClose}
	case ';':
		l.offset++
		return token{kind: statementEnd}
	}
	for l.offset < len(l.source) && !wordBoundary(l.source[l.offset]) {
		if l.offset-start == maxTokenBytes || !bareTokenByte(l.source[l.offset]) {
			return token{kind: invalid}
		}
		l.offset++
	}
	return token{kind: word, text: l.source[start:l.offset]}
}

func (l *lexer) skipWhitespaceAndComments() {
	for l.offset < len(l.source) {
		c := l.source[l.offset]
		switch {
		case whitespace(c):
			l.offset++
		case c == '#':
			for l.offset < len(l.source) && l.source[l.offset] != '\n' {
				l.offset++
			}
		default:
			return
		}
	}
}

func whitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

func wordBoundary(c byte) bool {
	return whitespace(c) || c == ';' || c == '{' || c == '}'
}

func bareTokenByte(c byte) bool {
	if alphaNumeric(c) {
		return true
	}
	switch c {
	case '-', '_', '.', ':', '/', '@', '+', '%', '=', ',':
		return true
	default:
		return false
	}
}

func alphaNumeric(c byte) bool {
	return lowerAlpha(c) || (c >= 'A' && c <= 'Z') || numeric(c)
}

func lowerAlpha(c byte) bool { return c >= 'a' && c <= 'z' }

func numeric(c byte) bool { return c >= '0' && c <= '9' }
