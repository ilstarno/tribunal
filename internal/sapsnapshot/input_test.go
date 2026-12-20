// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sapsnapshot

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	globalFixture     = "aaaaaaaa-0000-1234-8000-000000000001"
	subaccountFixture = "bbbbbbbb-0000-1234-8000-000000000002"
	rowFormat         = `{"guid":"%s","globalAccountGUID":"` + globalFixture + `","betaEnabled":false,"state":"OK"}`
	guidFormat        = "cccccccc-0000-1234-8000-%012x"
)

func TestSnapshotBounds(t *testing.T) {
	rows := []string{fmt.Sprintf(rowFormat, subaccountFixture)}
	for index := range maxSnapshotRows {
		rows = append(rows, fmt.Sprintf(rowFormat, fmt.Sprintf(guidFormat, index)))
	}
	cases := map[string]string{
		"bytes": strings.Repeat(" ", maxSnapshotBytes+1),
		"depth": strings.Repeat("[", maxSnapshotDepth+1) + strings.Repeat("]", maxSnapshotDepth+1),
		"rows":  `{"value":[` + strings.Join(rows, ",") + `]}`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := WriteBetaFeatures(t.Context(), globalFixture, subaccountFixture, strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("error %v, output %q", err, out.String())
			}
		})
	}
}

func FuzzSubaccountSnapshot(f *testing.F) {
	f.Add(`{"value":[]}`)
	f.Add(`{"value":[` + fmt.Sprintf(rowFormat, subaccountFixture) + `]}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := WriteBetaFeatures(t.Context(), globalFixture, subaccountFixture, strings.NewReader(input), &out); err != nil && out.Len() != 0 {
			t.Fatalf("error with partial output: %v", err)
		}
	})
}
