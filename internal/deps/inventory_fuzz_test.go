// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"io"
	"strings"
	"testing"
)

func FuzzDependencyInventories(f *testing.F) {
	f.Add(cargoExample)
	f.Add(`{"version":1,"dependencies":{"net8.0":{"Example.Lib":{"type":"Direct","resolved":"1.0.0"}}}}`)
	f.Add("example==1.0.0")
	f.Add("com.example:widget:1.0.0=runtimeClasspath\nempty=")
	f.Add(`{"packages":[{"name":"example/lib","version":"1.0"}],"packages-dev":[]}`)
	f.Add("# yarn lockfile v1\nexample@^1.0.0:\n  version \"1.0.0\"\n  resolved \"https://registry.npmjs.org/example/-/example-1.0.0.tgz\"\n")
	f.Add("")
	f.Fuzz(func(t *testing.T, input string) {
		for _, sample := range []struct {
			read      func(io.Reader) ([]Dependency, error)
			ecosystem Ecosystem
			evidence  Evidence
		}{
			{ReadCargo, Cargo, Resolved},
			{ReadNuGet, NuGet, Resolved},
			{ReadPyPI, PyPI, Declared},
			{ReadGradle, Maven, Resolved},
			{ReadComposer, Packagist, Resolved},
			{ReadYarn, NPM, Resolved},
		} {
			rows, err := sample.read(strings.NewReader(input))
			if err != nil && len(rows) != 0 {
				t.Fatal("partial inventory on error")
			}
			for _, row := range rows {
				if row.Ecosystem != sample.ecosystem || row.Evidence != sample.evidence || row.Name == "" || row.Version == "" {
					t.Fatalf("invalid row: %+v", row)
				}
			}
		}
	})
}
