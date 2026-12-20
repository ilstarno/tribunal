// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

const fixtureID = "0PS000000000001GAA"

func TestSnapshotBounds(t *testing.T) {
	tests := map[string]string{
		"bytes": strings.Repeat(" ", maxSnapshotBytes+1),
		"depth": strings.Repeat("[", maxSnapshotDepth+1) + strings.Repeat("]", maxSnapshotDepth+1),
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := WriteModifyAllData(t.Context(), fixtureID, strings.NewReader(raw), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("error %v, output %q", err, out.String())
			}
		})
	}
	if err := WriteModifyAllData(t.Context(), fixtureID, iotestError{}, io.Discard); !errors.Is(err, errSnapshot) {
		t.Fatal(err)
	}
}

type iotestError struct{}

func (iotestError) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func FuzzPermissionSetSnapshot(f *testing.F) {
	f.Add(`{"status":0}`)
	f.Add(`{"status":0,"result":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"PermissionSet"},"Id":"` + fixtureID + `","PermissionsModifyAllData":false}]}}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := WriteModifyAllData(t.Context(), fixtureID, strings.NewReader(input), &out); err != nil && out.Len() != 0 {
			t.Fatalf("error %v with partial output", err)
		}
	})
}
