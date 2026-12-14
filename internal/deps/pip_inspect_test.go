// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	pipTestFirst = `{"metadata":{"metadata_version":"2.4","name":"Example.Tools","version":"v1.0-RC1","summary":"not evidence","requires_dist":["other>=1"]},"metadata_location":"/home/example/example_tools.dist-info","installer":"pip","requested":true}`
	pipTestOther = `{"metadata":{"metadata_version":"2.1","name":"aardvark","version":"2.0.0"}}`
	pipTestStart = `{"version":"1","pip_version":"25.3","installed":[`
	pipTestEnd   = `],"environment":{"python_version":"3.13","sys_platform":"linux"}}`
	pipTestInput = pipTestStart + pipTestFirst + "," + pipTestOther + pipTestEnd
	pipTestEmpty = pipTestStart + pipTestEnd
)

func TestReadPipInspect(t *testing.T) {
	rows, err := ReadPipInspect(strings.NewReader(pipTestInput))
	expected := []Dependency{
		{Ecosystem: PyPI, Name: "aardvark", Version: "2.0.0", Locator: "installed/aardvark", Evidence: Observed},
		{Ecosystem: PyPI, Name: "example-tools", Version: "v1.0-RC1", Locator: "installed/example-tools", Evidence: Observed},
	}
	if err != nil || len(rows) != len(expected) {
		t.Fatalf("got %+v, %v; want %+v", rows, err, expected)
	}
	for i := range rows {
		if rows[i] != expected[i] {
			t.Fatalf("got %+v; want %+v", rows[i], expected[i])
		}
	}
	if rows, err := ReadPipInspect(strings.NewReader(pipTestEmpty)); err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("valid empty installation returned %+v, %v", rows, err)
	}
}

func TestReadPipInspectRejectsInvalidOrAmbiguousInventory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"unsupported version", strings.Replace(pipTestInput, `"version":"1"`, `"version":"2"`, 1), ErrPipInspectUnsupported},
		{"numeric version", strings.Replace(pipTestInput, `"version":"1"`, `"version":1`, 1), ErrPipInspectInvalid},
		{"missing pip version", strings.Replace(pipTestInput, `"pip_version":"25.3",`, "", 1), ErrPipInspectInvalid},
		{"trailing object", pipTestInput + "{}", ErrPipInspectInvalid},
		{"installed null", `{"version":"1","pip_version":"25.3","installed":null,"environment":{}}`, ErrPipInspectInvalid},
		{"environment null", strings.Replace(pipTestInput, `"environment":{`+`"python_version":"3.13","sys_platform":"linux"}`, `"environment":null`, 1), ErrPipInspectInvalid},
		{"missing environment", strings.Replace(pipTestInput, pipTestEnd, "]}", 1), ErrPipInspectInvalid},
		{"environment member null", strings.Replace(pipTestInput, `"sys_platform":"linux"`, `"sys_platform":null`, 1), ErrPipInspectInvalid},
		{"environment member bool", strings.Replace(pipTestInput, `"sys_platform":"linux"`, `"sys_platform":true`, 1), ErrPipInspectInvalid},
		{"duplicate member", strings.Replace(pipTestInput, `"name":"aardvark"`, `"name":"aardvark","name":"other"`, 1), ErrPipInspectInvalid},
		{"duplicate ignored member", strings.Replace(pipTestInput, `"summary":"not evidence"`, `"summary":{"x":1,"x":2}`, 1), ErrPipInspectInvalid},
		{"invalid utf-8", strings.Replace(pipTestInput, "not evidence", "\xff", 1), ErrPipInspectInvalid},
		{"null item", strings.Replace(pipTestInput, pipTestFirst, "null", 1), ErrPipInspectInvalid},
		{"missing metadata version", strings.Replace(pipTestInput, `"metadata_version":"2.4",`, "", 1), ErrPipInspectInvalid},
		{"private provenance", strings.Replace(pipTestInput, `"installer":"pip"`, `"direct_url":{"url":"file:///opt/local"}`, 1), ErrPipInspectUnsupported},
		{"unavailable direct provenance", strings.Replace(pipTestInput, `"installer":"pip"`, `"direct_url":null`, 1), ErrPipInspectUnsupported},
		{"normalized name conflict", strings.Replace(pipTestInput, "aardvark", "EXAMPLE_tools", 1), ErrPipInspectUnsupported},
		{"not pep 440", strings.Replace(pipTestInput, "v1.0-RC1", ">=1.0", 1), ErrPipInspectUnsupported},
		{"too many bytes", strings.Repeat(" ", pipInspectMaxBytes+1), ErrPipInspectLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ReadPipInspect(strings.NewReader(tc.input))
			if rows != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %+v, %v; want no rows and %v", rows, err, tc.want)
			}
		})
	}
}

func TestReadPipInspectRowLimit(t *testing.T) {
	var raw strings.Builder
	raw.WriteString(pipTestStart)
	for i := range pipInspectMaxRows + 1 {
		if i != 0 {
			raw.WriteByte(',')
		}
		fmt.Fprintf(&raw, `{"metadata":{"metadata_version":"2.1","name":"package-%d","version":"1.0"}}`, i)
	}
	raw.WriteString(pipTestEnd)
	if rows, err := ReadPipInspect(strings.NewReader(raw.String())); rows != nil || !errors.Is(err, ErrPipInspectLimit) {
		t.Fatalf("too many rows returned %d rows, %v", len(rows), err)
	}
}

func FuzzReadPipInspect(f *testing.F) {
	f.Add(pipTestInput)
	f.Add(pipTestEmpty)
	f.Add(pipTestInput + "{}")
	f.Add(strings.Replace(pipTestInput, `"installer":"pip"`, `"direct_url":null`, 1))
	f.Fuzz(func(t *testing.T, input string) {
		rows, err := ReadPipInspect(strings.NewReader(input))
		if err != nil && rows != nil {
			t.Fatal("partial result from failed inventory")
		}
		for i, row := range rows {
			if row.Ecosystem != PyPI || row.Evidence != Observed || row.Name == "" || row.Version == "" ||
				(i > 0 && rows[i-1].Name >= row.Name) {
				t.Fatalf("invalid or duplicate row: %+v", row)
			}
		}
	})
}
