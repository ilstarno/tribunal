// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"strings"
)

const (
	maxSnapshotBytes = 64 << 10
	maxSnapshotDepth = 24
	aliasSeparators  = "-_"
)

func readSnapshot(in io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(in, maxSnapshotBytes+1))
	if err != nil || len(raw) > maxSnapshotBytes {
		return nil, errSnapshot
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	for {
		if _, err := decoder.ReadToken(); err != nil {
			if err == io.EOF {
				return raw, nil
			}
			return nil, errSnapshot
		}
		if decoder.StackDepth() > maxSnapshotDepth {
			return nil, errSnapshot
		}
	}
}

func readObject(raw jsontext.Value, known ...string) (map[string]jsontext.Value, bool) {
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
	for key := range fields {
		normalized := strings.Map(func(r rune) rune {
			if strings.ContainsRune(aliasSeparators, r) {
				return -1
			}
			return r
		}, key)
		for _, field := range known {
			if key != field && strings.EqualFold(normalized, field) {
				return true
			}
		}
	}
	return false
}

func matchesInt(raw jsontext.Value, expected int) bool {
	var actual int
	return raw.Kind() == jsontext.KindNumber && json.Unmarshal(raw, &actual) == nil && actual == expected
}

func matchesString(raw jsontext.Value, expected string) bool {
	var actual string
	return raw.Kind() == jsontext.KindString && json.Unmarshal(raw, &actual) == nil && actual == expected
}
