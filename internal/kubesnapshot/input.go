// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import (
	"bytes"
	"encoding/json/jsontext"
	"io"
)

const (
	maxSnapshotBytes = 1 << 20
	maxSnapshotDepth = 48
)

func readSnapshot(in io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(in, maxSnapshotBytes+1))
	if err != nil || len(raw) > maxSnapshotBytes || !boundedJSON(raw) {
		return nil, errSnapshot
	}
	return raw, nil
}

func boundedJSON(raw []byte) bool {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	for {
		if _, err := dec.ReadToken(); err != nil {
			return err == io.EOF
		}
		if dec.StackDepth() > maxSnapshotDepth {
			return false
		}
	}
}
