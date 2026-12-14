// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps"
)

const (
	nugetFixture = `{"version":2,"dependencies":{
"net8.0":{"example.Lib":{"type":"Direct","requested":"[1.0.0, )","resolved":"1.0.0"},"Build Tools":{"type":"Project","dependencies":{}}},
"net9.0/win-x64":{"Example.Lib":{"type":"Transitive","resolved":"1.0.0.0"},"Pinned.Lib":{"type":"CentralTransitive","resolved":"3.4.5-preview.1"}},
"net10.0":{"Example.Lib":{"type":"Direct","resolved":"2.0.0"}}
}}`
	fixtureExample = "Example.Lib"
	fixturePinned  = "Pinned.Lib"
	fixtureLoc     = "packages.lock.json"
	maximumInput   = 4 << 20
)

func TestNuGetResolvedInventory(t *testing.T) {
	got, err := deps.ReadNuGet(strings.NewReader(nugetFixture))
	want := []deps.Dependency{
		{Ecosystem: deps.NuGet, Name: "example.Lib", Version: "1.0.0", Locator: fixtureLoc, Evidence: deps.Resolved},
		{Ecosystem: deps.NuGet, Name: fixtureExample, Version: "2.0.0", Locator: fixtureLoc, Evidence: deps.Resolved},
		{Ecosystem: deps.NuGet, Name: fixturePinned, Version: "3.4.5-preview.1", Locator: fixtureLoc, Evidence: deps.Resolved},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestNuGetInventoryRejectsUnsupportedAndMalformed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"alias format", `{"version":3,"net8.0":{"framework":"net8.0","dependencies":{}}}`, deps.ErrNuGetUnsupported},
		{"unknown type", `{"version":1,"dependencies":{"net8.0":{"A":{"type":"NewKind","resolved":"1.0.0"}}}}`, deps.ErrNuGetUnsupported},
		{"range not a resolution", `{"version":1,"dependencies":{"net8.0":{"A":{"type":"Direct","resolved":"[1.0.0, )"}}}}`, deps.ErrNuGetInvalid},
		{"duplicate case alias", `{"version":1,"dependencies":{"net8.0":{"A":{"type":"Direct","resolved":"1.0.0"},"a":{"type":"Transitive","resolved":"2.0.0"}}}}`, deps.ErrNuGetInvalid},
		{"duplicate JSON key", `{"version":1,"version":2,"dependencies":{}}`, deps.ErrNuGetInvalid},
		{"unknown field", `{"version":1,"dependencies":{"net8.0":{"A":{"type":"Direct","resolved":"1.0.0","unknown":true}}}}`, deps.ErrNuGetInvalid},
		{"null row", `{"version":1,"dependencies":{"net8.0":{"A":null}}}`, deps.ErrNuGetInvalid},
		{"size limit", strings.Repeat(" ", maximumInput+1), deps.ErrNuGetLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := deps.ReadNuGet(strings.NewReader(tc.input))
			if !errors.Is(err, tc.want) || got != nil {
				t.Fatalf("got %+v, %v; want no data, %v", got, err, tc.want)
			}
		})
	}
}
