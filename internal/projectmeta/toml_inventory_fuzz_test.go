// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"testing"
)

func FuzzProjectInventoryTOML(f *testing.F) {
	f.Add([]byte("[project]\ndependencies=['a']"), false)
	f.Add([]byte("[dependencies]\na={version='1'}"), true)
	f.Add([]byte("[project]\ndependencies=1"), false)
	f.Fuzz(func(t *testing.T, data []byte, cargo bool) {
		var out bytes.Buffer
		write := WritePyProject
		if cargo {
			write = WriteCargo
		}
		if err := write(t.Context(), bytes.NewReader(data), &out); err != nil {
			if out.Len() != 0 {
				t.Fatal("partial malformed-input output")
			}
			return
		}
		var decoded map[string]any
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
	})
}

func TestProjectInventoryTOMLCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, write := range []func(context.Context, io.Reader, io.Writer) error{WritePyProject, WriteCargo} {
		var out bytes.Buffer
		if err := write(ctx, bytes.NewReader(nil), &out); err != context.Canceled || out.Len() != 0 {
			t.Fatalf("cancellation: %v output %d", err, out.Len())
		}
	}
}
