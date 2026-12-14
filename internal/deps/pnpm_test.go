// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps/lockyaml"
)

func pnpmSyntheticLock() string {
	sha := "sha512-" + base64.StdEncoding.EncodeToString(make([]byte, 64))
	return strings.ReplaceAll(`lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:
  .:
    dependencies:
      '@scope/foo':
        specifier: ^1.0.0
        version: 1.2.3(bar@2.0.0(other@3.0.0))
    devDependencies:
      bar:
        specifier: ^2.0.0
        version: 2.0.0(other@3.0.0)
  packages/other:
    dependencies:
      other:
        specifier: ~3.0.0
        version: 3.0.0

packages:
  '@scope/foo@1.2.3':
    resolution: {integrity: INTEGRITY}
    engines: {node: '>=10'}
    os: [linux, "!win32"]
    peerDependencies:
      bar: ^2.0.0
    peerDependenciesMeta:
      bar:
        optional: true

  bar@2.0.0: {resolution: {integrity: INTEGRITY}}
  other@3.0.0: {resolution: {integrity: INTEGRITY}}

snapshots:
  '@scope/foo@1.2.3(bar@2.0.0(other@3.0.0))':
    dependencies:
      bar: 2.0.0(other@3.0.0)
  '@scope/foo@1.2.3(bar@2.0.0)': {}
  bar@2.0.0(other@3.0.0):
    dependencies:
      other: 3.0.0
  other@3.0.0: {}
`, "INTEGRITY", sha)
}

func TestPNPMLockInventory(t *testing.T) {
	input := pnpmSyntheticLock()
	want := []Dependency{
		{Ecosystem: NPM, Name: "@scope/foo", Version: "1.2.3", Locator: "@scope/foo@1.2.3", Evidence: Resolved},
		{Ecosystem: NPM, Name: "bar", Version: "2.0.0", Locator: "bar@2.0.0", Evidence: Resolved},
		{Ecosystem: NPM, Name: "other", Version: "3.0.0", Locator: "other@3.0.0", Evidence: Resolved},
	}
	for _, raw := range []string{input, strings.ReplaceAll(input, "\n", "\r\n")} {
		got, err := ReadPNPM(strings.NewReader(raw))
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("inventory: %+v; error: %v", got, err)
		}
	}
}

func TestPNPMRejectsUnsupportedWithoutPartialRows(t *testing.T) {
	input := pnpmSyntheticLock()
	for _, tc := range []struct{ name, data string }{
		{"other version", strings.Replace(input, "'9.0'", "'6.1'", 1)},
		{"duplicate key quotes", strings.Replace(input, "settings:", "'lockfileVersion': '9.0'\nsettings:", 1)},
		{"second document", input + "---\nlockfileVersion: '9.0'\nimporters: {. : {}}\n"},
		{"anchor", strings.Replace(input, "settings:", "settings: &fixture", 1)},
		{"alias", strings.Replace(input, "false", "*fixture", 1)},
		{"tag", strings.Replace(input, "'9.0'", "!!str 9.0", 1)},
		{"tarball", strings.Replace(input, "{integrity:", "{tarball: https://example.invalid/pkg.tgz, integrity:", 1)},
		{"registry revision", strings.Replace(input, "{integrity:", "{revision: 1, integrity:", 1)},
		{"bad digest", strings.Replace(input, "sha512-", "sha256-", 1)},
		{"npm alias", strings.Replace(input, "specifier: ^1.0.0", "specifier: 'npm:other@1.0.0'", 1)},
		{"workspace", strings.Replace(input, "specifier: ^1.0.0", "specifier: 'workspace:*'", 1)},
		{"hashed peer", strings.ReplaceAll(input, "bar@2.0.0(other@3.0.0)", "hashed-peer-context")},
		{"patch", strings.Replace(input, "packages:\n", "patchedDependencies: {foo: patch}\npackages:\n", 1)},
		{"missing snapshot", strings.Replace(input, "version: 3.0.0", "version: 3.0.1", 1)},
		{"unknown package version", strings.Replace(input, "'@scope/foo@1.2.3':", "'@scope/foo@1.2.4':", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReadPNPM(strings.NewReader(tc.data))
			if !errors.Is(err, ErrPNPMLock) || got != nil {
				t.Fatalf("inventory: %+v; error: %v", got, err)
			}
		})
	}
}

func TestPNPMBounds(t *testing.T) {
	got, err := ReadPNPM(strings.NewReader(strings.Repeat(" ", lockyaml.MaxBytes+1)))
	if !errors.Is(err, ErrPNPMLimit) || got != nil {
		t.Fatalf("inventory: %+v; error: %v", got, err)
	}
}

func FuzzPNPMLock(f *testing.F) {
	f.Add(pnpmSyntheticLock())
	f.Add("lockfileVersion: '9.0'\nimporters: {. : {}}\n")
	f.Fuzz(func(t *testing.T, input string) {
		rows, err := ReadPNPM(strings.NewReader(input))
		if err != nil && rows != nil {
			t.Fatal("partial inventory on parser failure")
		}
	})
}
