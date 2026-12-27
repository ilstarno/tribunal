// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"slices"
	"testing"
)

func TestFormatRegistry(t *testing.T) {
	seen := make(map[string]bool)
	for format := range Formats() {
		if seen[format] {
			t.Fatal("duplicated format")
		}
		seen[format] = true
		if writer, ok := Lookup(Format(format)); !ok || writer == nil {
			t.Fatal("advertised format has no handler")
		}
	}
	want := []string{"npm", "salesforce-dx", "apack", "angular", "composer", "dotnet-global", "go-mod", "maven-pom", "msbuild", "cargo", "pyproject"}
	if !slices.Equal(want, slices.Collect(Formats())) {
		t.Fatal("unexpected format list or order")
	}
	if _, ok := Lookup(Format("unsupported")); ok {
		t.Fatal("unsupported format advertised")
	}
}
