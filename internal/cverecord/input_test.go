// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cverecord

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

const (
	fixtureID    = "CVE-2099-0001"
	fixtureInput = `{"dataType":"CVE_RECORD","dataVersion":"5.2.0","cveMetadata":{"cveId":"` + fixtureID + `","state":"PUBLISHED","assignerOrgId":"0abc0000-1111-4222-8333-444444444444","serial":1},"containers":{"cna":{}}}`
)

func TestBoundedRecordInput(t *testing.T) {
	cases := map[string]string{
		"bytes": strings.Repeat(" ", maxRecordBytes+1),
		"depth": strings.Replace(fixtureInput, `"serial":1`, `"serial":1,"ignored":`+strings.Repeat("[", maxRecordDepth+1)+strings.Repeat("]", maxRecordDepth+1), 1),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Inspect(t.Context(), fixtureID, strings.NewReader(input), &out); !errors.Is(err, errRecord) || out.Len() != 0 {
				t.Fatalf("error %v, output %q", err, out.String())
			}
		})
	}
}

func FuzzCVERecordSnapshot(f *testing.F) {
	f.Add(fixtureInput)
	f.Add(`{}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := Inspect(t.Context(), fixtureID, strings.NewReader(input), &out); err != nil && out.Len() != 0 {
			t.Fatalf("error with partial output: %v", err)
		}
	})
}
