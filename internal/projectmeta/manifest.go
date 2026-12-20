// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
)

const (
	manifestBytes = 512 << 10
	manifestDepth = 32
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
