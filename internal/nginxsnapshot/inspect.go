// Project: Tribunal contributors
// Author: Indrit Zeqiri

package nginxsnapshot

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxInputBytes = 64 << 10
	maxDirectives = 256
	maxArguments  = 16
	locationName  = "location"
	includeName   = "include"
	autoindexName = "autoindex"
	rootSlash     = '/'
)

var errSnapshot = errors.New("invalid or unsupported Nginx location snapshot")

func Inspect(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(in, maxInputBytes+1))
	if err != nil || len(raw) > maxInputBytes || !utf8.Valid(raw) {
		return errSnapshot
	}
	source := string(raw)
	if strings.ContainsFunc(source, unsupportedSourceRune) {
		return errSnapshot
	}
	declared, err := parseLocation(ctx, &lexer{source: source})
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report{Version: reportVersion, Profile: profile, DeclaredState: declared, Assessment: configurationOnly})
}

func unsupportedSourceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\r', '\n':
		return false
	default:
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}
}

func parseLocation(ctx context.Context, input *lexer) (state, error) {
	header := input.next()
	path := input.next()
	if header.kind != word || header.text != locationName || path.kind != word || !literalPath(path.text) || input.next().kind != blockOpen {
		return absent, errSnapshot
	}
	declared := absent
	for count := 0; ; count++ {
		if err := ctx.Err(); err != nil {
			return absent, err
		}
		head := input.next()
		if head.kind == blockClose && input.next().kind == eof {
			return declared, nil
		}
		if count >= maxDirectives || head.kind != word || !validDirectiveName(head.text) {
			return absent, errSnapshot
		}
		value, ok := parseDirective(input, head.text)
		if !ok {
			return absent, errSnapshot
		}
		if value != absent {
			if declared != absent {
				return absent, errSnapshot
			}
			declared = value
		}
	}
}

func parseDirective(input *lexer, name string) (state, bool) {
	switch name {
	case includeName, locationName:
		return absent, false
	case autoindexName:
		arg := input.next()
		if arg.kind != word || input.next().kind != statementEnd {
			return absent, false
		}
		switch value := state(arg.text); value {
		case enabled, disabled:
			return value, true
		default:
			return absent, false
		}
	default:
		return absent, skipSimpleArguments(input)
	}
}

func skipSimpleArguments(input *lexer) bool {
	for count := 0; count <= maxArguments; count++ {
		switch input.next().kind {
		case statementEnd:
			return true
		case word:
			if count == maxArguments {
				return false
			}
		default:
			return false
		}
	}
	return false
}

func literalPath(value string) bool {
	if value[0] != rootSlash {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if !alphaNumeric(c) && c != rootSlash && c != '.' && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

func validDirectiveName(value string) bool {
	if !lowerAlpha(value[0]) {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if !lowerAlpha(c) && !numeric(c) && c != '_' {
			return false
		}
	}
	return true
}
