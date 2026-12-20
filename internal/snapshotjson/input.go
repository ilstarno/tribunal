// Project: Tribunal contributors
// Author: Indrit Zeqiri

package snapshotjson

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"strings"
)

var aliasSeparators = strings.NewReplacer("-", "", "_", "")

func Read(in io.Reader, maxBytes int64, maxDepth int) (jsontext.Value, bool) {
	raw, err := io.ReadAll(io.LimitReader(in, maxBytes+1))
	if err != nil || int64(len(raw)) > maxBytes {
		return nil, false
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	for {
		if _, err := decoder.ReadToken(); err != nil {
			if err == io.EOF {
				return raw, true
			}
			return nil, false
		}
		if decoder.StackDepth() > maxDepth {
			return nil, false
		}
	}
}

func Object(raw jsontext.Value, known ...string) (map[string]jsontext.Value, bool) {
	if raw.Kind() != jsontext.KindBeginObject {
		return nil, false
	}
	var fields map[string]jsontext.Value
	if json.Unmarshal(raw, &fields) != nil || hasAlias(fields, known) {
		return nil, false
	}
	return fields, true
}

func hasAlias(fields map[string]jsontext.Value, known []string) bool {
	normalizedKnown := make([]string, len(known))
	for i, name := range known {
		normalizedKnown[i] = aliasSeparators.Replace(name)
	}
	for key := range fields {
		normalized := aliasSeparators.Replace(key)
		for i, name := range known {
			if key != name && strings.EqualFold(normalized, normalizedKnown[i]) {
				return true
			}
		}
	}
	return false
}

func String(raw jsontext.Value) (string, bool) {
	var value string
	ok := raw.Kind() == jsontext.KindString && json.Unmarshal(raw, &value) == nil
	return value, ok
}
