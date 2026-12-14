// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps"
	"github.com/ilstarno/tribunal/internal/deps/npm"
)

const npmInventorySample = `{
  "lockfileVersion": 2,
  "packages": {
    "node_modules/x/node_modules/@scope/lib": {"version": "1.2.3-beta.1+build", "dev": true},
    "node_modules/x": {"version": "2.3.4"},
    "": {"name": "project", "version": "1.0.0"},
    "node_modules/alias": {"name": "@scope/lib", "version": "3.0.0"}
  },
  "dependencies": {"legacy": {"version": "9.9.9"}}
}`

func TestNPMInventory(t *testing.T) {
	for _, src := range []string{npmInventorySample, strings.Replace(npmInventorySample, ": 2,", ": 3,", 1)} {
		got, err := npm.Read(strings.NewReader(src))
		want := []deps.Dependency{
			{Ecosystem: deps.NPM, Name: "@scope/lib", Version: "3.0.0", Locator: "node_modules/alias", Evidence: deps.Resolved},
			{Ecosystem: deps.NPM, Name: "x", Version: "2.3.4", Locator: "node_modules/x", Evidence: deps.Resolved},
			{Ecosystem: deps.NPM, Name: "@scope/lib", Version: "1.2.3-beta.1+build", Locator: "node_modules/x/node_modules/@scope/lib", Evidence: deps.Resolved},
		}
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("got %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestNPMInventoryRejectsUnsupportedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		lock string
		want error
	}{
		{"v1", `{"lockfileVersion":1,"packages":{}}`, npm.ErrUnsupportedVersion},
		{"missing packages", `{"lockfileVersion":3}`, npm.ErrInvalidLock},
		{"missing version", `{"lockfileVersion":3,"packages":{"node_modules/x":{}}}`, npm.ErrInvalidLock},
		{"range", `{"lockfileVersion":3,"packages":{"node_modules/x":{"version":"^1.2.3"}}}`, npm.ErrInvalidLock},
		{"duplicate", `{"lockfileVersion":3,"packages":{"node_modules/x":{"version":"1.2.3","version":"2.0.0"}}}`, npm.ErrInvalidLock},
		{"link", `{"lockfileVersion":3,"packages":{"node_modules/x":{"link":true,"resolved":"../x"}}}`, npm.ErrUnsupportedLayout},
		{"workspace", `{"lockfileVersion":3,"packages":{"packages/ui":{"version":"1.2.3"}}}`, npm.ErrUnsupportedLayout},
		{"traversal", `{"lockfileVersion":3,"packages":{"../node_modules/x":{"version":"1.0.0"}}}`, npm.ErrInvalidLock},
		{"oversized", strings.Repeat(" ", (8<<20)+1), npm.ErrLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := npm.Read(strings.NewReader(tc.lock))
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %+v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
