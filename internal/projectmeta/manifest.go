// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/document"
)

const (
	manifestBytes = document.MaxBytes
	manifestDepth = document.MaxDepth
	reportVersion = 1
	objectKind    = '{'
	stringKind    = '"'
)

func readManifest(ctx context.Context, in io.Reader, invalid error) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(in, manifestBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > manifestBytes || !validDocument(body) {
		return nil, invalid
	}
	return body, nil
}

func validDocument(body []byte) bool {
	d := jsontext.NewDecoder(bytes.NewReader(body))
	if d.PeekKind() != objectKind {
		return false
	}
	for {
		if _, err := d.ReadToken(); err != nil || d.StackDepth() > manifestDepth {
			return false
		}
		if d.StackDepth() == 0 {
			_, err := d.ReadToken()
			return err == io.EOF
		}
	}
}

func manifestString(raw jsontext.Value) (string, bool) {
	var value string
	if raw.Kind() != stringKind || json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

func readObject(raw jsontext.Value) (map[string]jsontext.Value, bool) {
	var items map[string]jsontext.Value
	if raw.Kind() != objectKind || json.Unmarshal(raw, &items) != nil {
		return nil, false
	}
	return items, true
}

func readStringObject(raw jsontext.Value) (map[string]jsontext.Value, bool) {
	items, ok := readObject(raw)
	if !ok {
		return nil, false
	}
	for _, item := range items {
		if _, ok := manifestString(item); !ok {
			return nil, false
		}
	}
	return items, true
}

func countStringArray(raw jsontext.Value) (int, bool) {
	const arrayKind = '['
	var items []jsontext.Value
	if raw.Kind() != arrayKind || json.Unmarshal(raw, &items) != nil {
		return 0, false
	}
	for _, item := range items {
		if _, ok := manifestString(item); !ok {
			return 0, false
		}
	}
	return len(items), true
}
