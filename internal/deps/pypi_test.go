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
	pythonRequirements    = "requirements.txt"
	pythonMaxFileBytes    = 1 << 20
	pythonMaxLineBytes    = 4096
	pythonObservedVersion = "01.002RC1+Local.Build"
)

func TestPythonExactRequirementsInventory(t *testing.T) {
	input := "\xef\xbb\xbf# pinned\r\n\r\n  Friendly._-Bard  ==  1.2.3 # why\r\nWidget\t==\t" + pythonObservedVersion
	got, err := deps.ReadPyPI(strings.NewReader(input))
	want := []deps.Dependency{
		{Ecosystem: deps.PyPI, Name: "friendly-bard", Version: "1.2.3", Locator: pythonRequirements, Evidence: deps.Declared},
		{Ecosystem: deps.PyPI, Name: "widget", Version: pythonObservedVersion, Locator: pythonRequirements, Evidence: deps.Declared},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestPythonRequirementsRejectUnsupportedWithoutPartialInventory(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        error
	}{
		{"bare", "Pkg", deps.ErrPyPIUnsupported},
		{"range", "Pkg>=1.2.3,<2", deps.ErrPyPIUnsupported},
		{"wildcard", "Pkg==1.*", deps.ErrPyPIUnsupported},
		{"arbitrary equality", "Pkg===whatever", deps.ErrPyPIUnsupported},
		{"url", "Pkg @ https://example.invalid/file", deps.ErrPyPIUnsupported},
		{"editable", "-e ./pkg", deps.ErrPyPIUnsupported},
		{"include", "-r other.txt", deps.ErrPyPIUnsupported},
		{"marker", `Pkg==1.2.3; python_version < "3.12"`, deps.ErrPyPIUnsupported},
		{"extra", "Pkg[docs]==1.2.3", deps.ErrPyPIUnsupported},
		{"hash", "Pkg==1.2.3 --hash=sha256:abcd", deps.ErrPyPIUnsupported},
		{"continued comment", "Pkg==1.2.3 # note \\", deps.ErrPyPIUnsupported},
		{"encoding", "# coding: latin-1", deps.ErrPyPIUnsupported},
		{"duplicate normalized name", "Sample._-Pkg==1.2.3", deps.ErrPyPIInvalid},
		{"invalid utf8", "\xff", deps.ErrPyPIInvalid},
		{"overlong line", strings.Repeat("x", pythonMaxLineBytes+1), deps.ErrPyPILimit},
		{"overlong file", strings.Repeat("x", pythonMaxFileBytes+1), deps.ErrPyPILimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := deps.ReadPyPI(strings.NewReader("sample-pkg==1.2.3\n" + tc.input + "\n"))
			if !errors.Is(err, tc.want) || got != nil {
				t.Fatalf("got %+v, %v; want %v and no results", got, err, tc.want)
			}
		})
	}
}
