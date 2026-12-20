// Project: Tribunal contributors
// Author: Indrit Zeqiri

package openvex

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

const (
	testEnvelope       = `{"@context":"https://openvex.dev/ns/v0.2.0","@id":"urn:example:document","author":"test","timestamp":"2099-04-03T07:06:05Z","version":1,"statements":[`
	testEnvelopeEnd    = `]}`
	testProduct        = `{"@id":"pkg:generic/test"}`
	testStatementStart = `{"status":"fixed","vulnerability":{"name":"example-1"},"products":[`
	testStatementEnd   = `]}`
	testStatement      = testStatementStart + testProduct + testStatementEnd
	testSnapshot       = testEnvelope + testStatement + testEnvelopeEnd
)

func TestOpenVEXSnapshotBounds(t *testing.T) {
	cases := map[string]string{
		"bytes":      strings.Repeat(" ", maxSnapshotBytes+1),
		"depth":      strings.Repeat("[", maxSnapshotDepth+1) + strings.Repeat("]", maxSnapshotDepth+1),
		"statements": testEnvelope + strings.Repeat(testStatement+",", maxStatements) + testStatement + testEnvelopeEnd,
		"products":   testEnvelope + testStatementStart + strings.Repeat(testProduct+",", maxProducts) + testProduct + testStatementEnd + testEnvelopeEnd,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Inspect(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("error %v, output %q", err, out.String())
			}
		})
	}
}

func FuzzOpenVEXSnapshot(f *testing.F) {
	f.Add(testSnapshot)
	f.Add(testEnvelope + testEnvelopeEnd)
	f.Add(`{}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(input), &out); err != nil && out.Len() != 0 {
			t.Fatalf("error with partial output: %v", err)
		}
	})
}
