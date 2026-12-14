// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"bytes"
	"context"
)

const (
	ruleABAPNativeSQL = "abap.security.native-sql-review"
	abapExecute       = "EXEC"
	abapSQL           = "SQL"
	abapEndExecute    = "ENDEXEC"
	abapPeriod        = '.'
	abapComment       = '"'
	abapLineComment   = '*'
	abapTextQuote     = '\''
	abapStringQuote   = '`'
	abapTemplate      = '|'
	abapTemplateStart = '{'
	abapTemplateEnd   = '}'
	abapEscape        = '\\'
	abapMaxNesting    = 32
)

type abapStatement uint8

const (
	abapAtStart abapStatement = iota
	abapAfterExecute
	abapAfterSQL
	abapOther
)

func inspectABAP(ctx context.Context, path string, source []byte) ([]finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(source) > maxSourceBytes {
		return nil, ErrSourceSize
	}
	l := abapLexer{source: bytes.TrimPrefix(source, []byte("\xef\xbb\xbf")), line: 1}
	found := make([]finding, 0)
	statement := abapAtStart
	executeLine := 0
	for l.index < len(l.source) && l.err == nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if l.trivia() {
			continue
		}
		current := l.source[l.index]
		switch {
		case current == abapPeriod:
			l.advance()
			if statement == abapAfterSQL {
				if len(found) == maxFindings {
					return nil, ErrFindingsLimit
				}
				found = append(found, finding{Rule: ruleABAPNativeSQL, Path: path, Line: executeLine})
				l.skipSQL()
			}
			statement = abapAtStart
		case abapWordByte(current):
			word := l.word()
			switch {
			case statement == abapAtStart && bytes.EqualFold(word, []byte(abapExecute)):
				statement, executeLine = abapAfterExecute, l.line
			case statement == abapAfterExecute && bytes.EqualFold(word, []byte(abapSQL)):
				statement = abapAfterSQL
			default:
				statement = abapOther
			}
		default:
			statement = abapOther
			if !l.literal(0) {
				l.advance()
			}
		}
	}
	if l.err != nil {
		return nil, l.err
	}
	return found, ctx.Err()
}

type abapLexer struct {
	err    error
	source []byte
	index  int
	line   int
	column int
}

func (l *abapLexer) advance() {
	if l.source[l.index] == '\n' {
		l.line++
		l.column = 0
	} else {
		l.column++
	}
	l.index++
}

func (l *abapLexer) trivia() bool {
	current := l.source[l.index]
	switch {
	case current == abapComment || current == abapLineComment && l.column == 0:
		l.skipLine()
	case current == ' ' || current == '\t' || current == '\r' || current == '\n':
		l.advance()
	default:
		return false
	}
	return true
}

func (l *abapLexer) skipLine() {
	for l.index < len(l.source) && l.source[l.index] != '\n' {
		l.advance()
	}
}

func (l *abapLexer) word() []byte {
	start := l.index
	for l.index < len(l.source) && abapWordByte(l.source[l.index]) {
		l.advance()
	}
	return l.source[start:l.index]
}

func abapWordByte(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_'
}

func (l *abapLexer) literal(depth int) bool {
	delimiter := l.source[l.index]
	switch delimiter {
	case abapTextQuote, abapStringQuote:
		l.quoted(delimiter)
	case abapTemplate:
		if depth == abapMaxNesting {
			l.err = errSyntaxBudget
		} else {
			l.template(depth + 1)
		}
	default:
		return false
	}
	return true
}

func (l *abapLexer) quoted(delimiter byte) {
	l.advance()
	for l.index < len(l.source) {
		current := l.source[l.index]
		l.advance()
		if current != delimiter {
			continue
		}
		if l.index == len(l.source) || l.source[l.index] != delimiter {
			return
		}
		l.advance()
	}
	l.err = ErrSourceSyntax
}

func (l *abapLexer) template(depth int) {
	l.advance()
	for l.index < len(l.source) && l.err == nil {
		current := l.source[l.index]
		l.advance()
		switch current {
		case abapTemplate:
			return
		case abapEscape:
			if l.index < len(l.source) {
				l.advance()
			}
		case abapTemplateStart:
			l.templateExpression(depth)
		}
	}
	if l.err == nil {
		l.err = ErrSourceSyntax
	}
}

func (l *abapLexer) templateExpression(depth int) {
	for l.index < len(l.source) && l.err == nil {
		if l.source[l.index] == abapTemplateEnd {
			l.advance()
			return
		}
		if !l.trivia() && !l.literal(depth) {
			l.advance()
		}
	}
	if l.err == nil {
		l.err = ErrSourceSyntax
	}
}

func (l *abapLexer) skipSQL() {
	// resume only at a standalone end marker; embedded sql is not abap
	l.skipLine()
	for l.index < len(l.source) {
		l.advance()
		start := l.index
		l.skipLine()
		closing, _, _ := bytes.Cut(l.source[start:l.index], []byte{abapComment})
		closing = bytes.TrimSpace(closing)
		if len(closing) == 0 || closing[len(closing)-1] != abapPeriod {
			continue
		}
		word := bytes.TrimSpace(closing[:len(closing)-1])
		if bytes.EqualFold(word, []byte(abapEndExecute)) {
			return
		}
	}
	l.err = ErrSourceSyntax
}
