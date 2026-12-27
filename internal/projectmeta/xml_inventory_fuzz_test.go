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

func FuzzProjectInventoryXML(f *testing.F) {
	f.Add([]byte(`<project><dependencies><dependency/></dependencies></project>`), false)
	f.Add([]byte(`<Project Sdk="Microsoft.NET.Sdk.Web"/>`), true)
	f.Add([]byte(`<!DOCTYPE project><project/>`), false)
	f.Fuzz(func(t *testing.T, data []byte, msbuild bool) {
		var out bytes.Buffer
		write := WriteMaven
		if msbuild {
			write = WriteMSBuild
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

func TestProjectInventoryXMLCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, write := range []func(context.Context, io.Reader, io.Writer) error{WriteMaven, WriteMSBuild, WriteGoModule} {
		var out bytes.Buffer
		if err := write(ctx, bytes.NewReader(nil), &out); err != context.Canceled || out.Len() != 0 {
			t.Fatalf("cancellation: %v output %d", err, out.Len())
		}
	}
}
