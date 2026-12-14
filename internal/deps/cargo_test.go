// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"io"
	"strings"
	"testing"
)

const cargoExample = `# generated fixture
version = 4

[[package]]
name = "workspace"
version = "0.1.0"
dependencies = [
 "sample 1.2.3",
]

[[package]]
name = "sample"
version = "1.2.3"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
`

func TestCargoRegistryInventory(t *testing.T) {
	for _, fixture := range []string{cargoExample, strings.Replace(cargoExample, "version = 4", "version = 3", 1)} {
		rows, err := ReadCargo(strings.NewReader(fixture))
		if err != nil || len(rows) != 1 || rows[0] != (Dependency{
			Ecosystem: Cargo, Name: "sample", Version: "1.2.3", Locator: "sample@1.2.3", Evidence: Resolved,
		}) {
			t.Fatalf("got %v, %v", rows, err)
		}
	}
}

func TestCargoRejection(t *testing.T) {
	for _, tc := range []struct {
		text string
		want error
	}{
		{strings.Replace(cargoExample, cargoRegistry, "git+https://example.invalid/repo", 1), ErrCargoSource},
		{strings.Replace(cargoExample, "eeeeee", "broken", 1), ErrCargoLock},
		{strings.Replace(cargoExample, "1.2.3\"", "1.02.3\"", 1), ErrCargoLock},
		{strings.Replace(cargoExample, "name = \"workspace\"", "name = \"workspace\"\nname = \"second\"", 1), ErrCargoLock},
		{"version = 2", ErrCargoLock},
		{"version = 4\n[metadata]", ErrCargoLock},
		{strings.Repeat(" ", cargoMaxBytes+1), ErrCargoLimit},
	} {
		rows, err := ReadCargo(strings.NewReader(tc.text))
		if rows != nil || !errors.Is(err, tc.want) {
			t.Fatalf("got %v, %v; want %v", rows, err, tc.want)
		}
	}
}

func FuzzLockInventories(f *testing.F) {
	f.Add(cargoExample)
	f.Add(`{"version":1,"dependencies":{"net8.0":{"Example.Lib":{"type":"Direct","resolved":"1.0.0"}}}}`)
	f.Add("")
	f.Fuzz(func(t *testing.T, input string) {
		for _, sample := range []struct {
			read      func(io.Reader) ([]Dependency, error)
			ecosystem Ecosystem
		}{
			{ReadCargo, Cargo},
			{ReadNuGet, NuGet},
		} {
			rows, err := sample.read(strings.NewReader(input))
			if err != nil && len(rows) != 0 {
				t.Fatal("partial inventory on error")
			}
			for _, row := range rows {
				if row.Ecosystem != sample.ecosystem || row.Evidence != Resolved || row.Name == "" || row.Version == "" {
					t.Fatalf("invalid row: %+v", row)
				}
			}
		}
	})
}
