// Project: Tribunal contributors
// Author: Indrit Zeqiri

package haproxysnapshot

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
	maxSnapshotBytes = 64 << 10
	maxDeclarations  = 256
	globalKeyword    = "global"
)

var errSnapshot = errors.New("invalid or unsupported HAProxy global stats sockets snapshot")

func Inspect(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(in, maxSnapshotBytes+1))
	if err != nil || len(raw) > maxSnapshotBytes || !utf8.Valid(raw) {
		return errSnapshot
	}
	source := string(raw)
	if strings.ContainsFunc(source, unsupportedRune) {
		return errSnapshot
	}
	result, err := parseGlobal(ctx, source)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, result)
}

func unsupportedRune(r rune) bool {
	switch r {
	case ' ', '\t', '\r', '\n':
		return false
	default:
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}
}

func parseGlobal(ctx context.Context, source string) (report, error) {
	result := report{Version: reportVersion, Profile: profile, Assessment: configurationOnly}
	hasHeader := false
	declarations := 0
	for line := range strings.Lines(source) {
		if err := ctx.Err(); err != nil {
			return report{}, err
		}
		tokens, ok := splitLine(line)
		if !ok {
			return report{}, errSnapshot
		}
		if len(tokens) == 0 {
			continue
		}
		if !hasHeader {
			if len(tokens) != headerTokens || tokens[0] != globalKeyword {
				return report{}, errSnapshot
			}
			hasHeader = true
			continue
		}
		declared, ok := parseSocket(tokens)
		if !ok || declarations >= maxDeclarations {
			return report{}, errSnapshot
		}
		result.add(declared)
		declarations++
	}
	if !hasHeader {
		return report{}, errSnapshot
	}
	return result, nil
}
