// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps"
	"github.com/ilstarno/tribunal/internal/deps/gomod"
)

const (
	goManifest         = "go.mod"
	goModule           = "module example.org/project\n"
	goDependency       = "example.org/direct"
	goSecondDependency = "example.org/also/v2"
	goVersion          = "v1.2.3"
	goSecondVersion    = "v2.0.0-20261214000400-123456789abc"
	goInventoryLimit   = 1 << 20
)

func TestGoDirectDependencyInventory(t *testing.T) {
	input := goModule + "go 1.27\ntoolchain go1.27.5\n\nrequire " + goDependency + " " + goVersion + "\n" +
		"require (\n\t" + goSecondDependency + " " + goSecondVersion + " // explicit\n" +
		"\texample.org/transitive v1.0.0 // indirect\n" +
		"\texample.org/reason v1.0.0 // indirect; generated\n)\n"
	input = strings.ReplaceAll(input, "\n", "\r\n")
	got, err := gomod.Read(strings.NewReader(input))
	want := []deps.Dependency{
		{Ecosystem: deps.Go, Name: goDependency, Version: goVersion, Locator: goManifest, Evidence: deps.Declared},
		{Ecosystem: deps.Go, Name: goSecondDependency, Version: goSecondVersion, Locator: goManifest, Evidence: deps.Declared},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("inventory: %+v, %v", got, err)
	}
}

func TestGoInventoryRejectsIncompleteResults(t *testing.T) {
	valid := goModule + "require " + goDependency + " " + goVersion + "\n"
	for _, tc := range []struct {
		name   string
		append string
		want   error
	}{
		{"replace", "replace example.org/direct => ./fork\n", gomod.ErrUnsupported},
		{"exclude", "exclude example.org/direct v1.2.3\n", gomod.ErrUnsupported},
		{"unclosed block", "require (\nexample.org/other v1.0.0\n", gomod.ErrManifest},
		{"duplicate", "require example.org/direct v1.2.3 // indirect\n", gomod.ErrManifest},
		{"floating version", "require example.org/other latest\n", gomod.ErrUnsupported},
		{"malformed path", "require example.org/../private v1.0.0\n", gomod.ErrUnsupported},
		{"non-utf8", "\xff", gomod.ErrManifest},
		{"size limit", strings.Repeat(" ", goInventoryLimit), gomod.ErrLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gomod.Read(strings.NewReader(valid + tc.append))
			if !errors.Is(err, tc.want) || got != nil {
				t.Fatalf("inventory: %+v, %v; want no results and %v", got, err, tc.want)
			}
		})
	}
}
