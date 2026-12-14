// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/scan"
)

func TestReadSelection(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{`["z.ts", "src/a.go", "src\/a.go", "a.go"]`, []string{"a.go", "src/a.go", "z.ts"}},
		{`[]`, []string{}},
		{`["` + strings.Repeat("d/", 32) + `a.go"]`, []string{strings.Repeat("d/", 32) + "a.go"}},
	} {
		got, err := scan.ReadSelection(strings.NewReader(tc.input))
		if err != nil || got == nil || !slices.Equal(got, tc.want) {
			t.Fatalf("got %v, %v; want %v", got, err, tc.want)
		}
	}
}

func TestReadSelectionRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"null", `null`, scan.ErrSelection},
		{"object", `{"file":"a.go"}`, scan.ErrSelection},
		{"null entry", `["a.go", null]`, scan.ErrSelection},
		{"number", `["a.go", 1]`, scan.ErrSelection},
		{"traversal", `["a.go", "src/../a.go"]`, scan.ErrSelection},
		{"absolute", `["/tmp/a.go"]`, scan.ErrSelection},
		{"backslash", `["folder\\a.go"]`, scan.ErrSelection},
		{"control", `["bad\u0000name.go"]`, scan.ErrSelection},
		{"invalid UTF-8", "[\"" + string([]byte{0xff}) + "\"]", scan.ErrSelection},
		{"second document", `["a.go"] []`, scan.ErrSelection},
		{"over depth", `["` + strings.Repeat("d/", 33) + `a.go"]`, scan.ErrSelectionLimit},
		{"over count before deduplication", "[" + strings.Repeat(`"a.go",`, 4096) + `"a.go"]`, scan.ErrSelectionLimit},
		{"over bytes", strings.Repeat(" ", (1<<20)+1), scan.ErrSelectionLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scan.ReadSelection(strings.NewReader(tc.input))
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
