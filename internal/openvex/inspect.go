// Project: Tribunal contributors
// Author: Indrit Zeqiri

package openvex

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	contextKey       = "@context"
	idKey            = "@id"
	authorKey        = "author"
	timestampKey     = "timestamp"
	versionKey       = "version"
	statementsKey    = "statements"
	documentContext  = "https://openvex.dev/ns/v0.2.0"
	maxSnapshotBytes = 1 << 20
	maxSnapshotDepth = 48
	maxStatements    = 1024
	maxProducts      = 256
	maxIdentifier    = 2048
)

var errSnapshot = errors.New("invalid or unsupported OpenVEX 0.2.0 snapshot")

func Inspect(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxSnapshotBytes, maxSnapshotDepth)
	if !ok {
		return errSnapshot
	}
	result, err := inspectDocument(ctx, raw)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, result)
}

func inspectDocument(ctx context.Context, raw jsontext.Value) (report, error) {
	doc, ok := snapshotjson.Object(raw, contextKey, idKey, authorKey, timestampKey, versionKey, statementsKey)
	if !ok || !validMetadata(doc) {
		return report{}, errSnapshot
	}
	result := report{Version: reportVersion, Format: reportFormat, Verification: unverified}
	err := eachValue(ctx, doc[statementsKey], maxStatements, func(raw jsontext.Value) bool {
		value, ok := readStatement(ctx, raw)
		if !ok {
			return false
		}
		result.Counts.add(value)
		result.StatementCount++
		return true
	})
	if err != nil {
		return report{}, err
	}
	if result.StatementCount == 0 {
		return report{}, errSnapshot
	}
	return result, nil
}

func validMetadata(doc map[string]jsontext.Value) bool {
	contextID, _ := snapshotjson.String(doc[contextKey])
	timestamp, _ := snapshotjson.String(doc[timestampKey])
	if contextID != documentContext || !absoluteID(doc[idKey]) || !nonblank(doc[authorKey]) ||
		doc[versionKey].Kind() != jsontext.KindNumber {
		return false
	}
	var version uint64
	if json.Unmarshal(doc[versionKey], &version) != nil || version == 0 {
		return false
	}
	_, err := time.Parse(time.RFC3339, timestamp)
	return err == nil
}

func absoluteID(raw jsontext.Value) bool {
	value, ok := snapshotjson.String(raw)
	if !ok || len(value) > maxIdentifier || strings.ContainsFunc(value, forbiddenIdentifierRune) {
		return false
	}
	id, err := url.Parse(value)
	return err == nil && id.IsAbs() && (id.Host != "" || id.Path != "" || id.Opaque != "")
}

func forbiddenIdentifierRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
}

func nonblank(raw jsontext.Value) bool {
	text, ok := snapshotjson.String(raw)
	return ok && strings.TrimSpace(text) != ""
}

func eachValue(ctx context.Context, raw jsontext.Value, limit int, visit func(jsontext.Value) bool) error {
	if raw.Kind() != jsontext.KindBeginArray {
		return errSnapshot
	}
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.ReadToken(); err != nil {
		return errSnapshot
	}
	for count := 0; dec.PeekKind() != jsontext.KindEndArray; count++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if count >= limit {
			return errSnapshot
		}
		item, err := dec.ReadValue()
		if err != nil || !visit(item) {
			if err := ctx.Err(); err != nil {
				return err
			}
			return errSnapshot
		}
	}
	return nil
}
