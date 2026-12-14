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
	cycloneTestStart = `{"bomFormat":"CycloneDX","specVersion":"1.6","version":1,"components":[`
	cycloneTestEnd   = `],"metadata":{"component":{"type":"application","name":"subject","version":"1.1.0"}},"dependencies":[]}`
	cycloneTestNPM   = `{"type":"library","group":"@sample","name":"web","version":"1.2.3+build","purl":"pkg:npm/%40sample/web@1.2.3%2Bbuild","scope":"required"}`
	cycloneTestPyPI  = `{"type":"library","name":"Pip_Demo","version":"1!2.0","purl":"pkg:pypi/pip-demo@1%212.0.0"}`
	cycloneTestInput = cycloneTestStart + cycloneTestNPM + "," + cycloneTestPyPI + cycloneTestEnd
	cycloneTestEmpty = cycloneTestStart + cycloneTestEnd
)

func TestReadCycloneDX(t *testing.T) {
	rows, err := ReadCycloneDX(strings.NewReader(cycloneTestInput))
	expected := []Dependency{
		{Ecosystem: PyPI, Name: "pip-demo", Version: "1!2.0", Locator: "components/PyPI/pip-demo@1!2.0", Evidence: SBOM},
		{Ecosystem: NPM, Name: "@sample/web", Version: "1.2.3+build", Locator: "components/npm/@sample/web@1.2.3+build", Evidence: SBOM},
	}
	if err != nil || len(rows) != len(expected) {
		t.Fatalf("got %+v, %v; want %+v", rows, err, expected)
	}
	for i := range rows {
		if rows[i] != expected[i] {
			t.Fatalf("got %+v; want %+v", rows[i], expected[i])
		}
	}
	if rows, err := ReadCycloneDX(strings.NewReader(cycloneTestEmpty)); err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("valid empty inventory returned %+v, %v", rows, err)
	}
	alternate := strings.Replace(cycloneTestNPM, "1.2.3", "2.0.0", 2)
	if rows, err := ReadCycloneDX(strings.NewReader(cycloneTestStart + cycloneTestNPM + "," + alternate + cycloneTestEnd)); err != nil || len(rows) != 2 {
		t.Fatalf("distinct versions returned %+v, %v", rows, err)
	}
}

func TestReadCycloneDXRefusesInvalidOrAmbiguousInventory(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        error
	}{
		{"unknown spec", strings.Replace(cycloneTestInput, `"1.6"`, `"1.7"`, 1), ErrCycloneDXUnsupported},
		{"wrong format", strings.Replace(cycloneTestInput, `"CycloneDX"`, `"SPDX"`, 1), ErrCycloneDXUnsupported},
		{"trailing object", cycloneTestInput + "{}", ErrCycloneDXInvalid},
		{"null list", `{"bomFormat":"CycloneDX","specVersion":"1.6","components":null}`, ErrCycloneDXInvalid},
		{"absent list", `{"bomFormat":"CycloneDX","specVersion":"1.6"}`, ErrCycloneDXInvalid},
		{"duplicate field", strings.Replace(cycloneTestInput, `"name":"web"`, `"name":"web","name":"other"`, 1), ErrCycloneDXInvalid},
		{"duplicate ignored field", strings.Replace(cycloneTestInput, `"dependencies":[]`, `"dependencies":[{"a":0,"a":1}]`, 1), ErrCycloneDXInvalid},
		{"invalid utf8", strings.Replace(cycloneTestInput, "subject", "\xff", 1), ErrCycloneDXInvalid},
		{"null component", cycloneTestStart + "null" + cycloneTestEnd, ErrCycloneDXInvalid},
		{"null provenance group", strings.Replace(cycloneTestInput, `"group":"@sample"`, `"group":null`, 1), ErrCycloneDXInvalid},
		{"unsupported scope", strings.Replace(cycloneTestInput, `"scope":"required"`, `"scope":"optional"`, 1), ErrCycloneDXUnsupported},
		{"excluded scope", strings.Replace(cycloneTestInput, `"scope":"required"`, `"scope":"excluded"`, 1), ErrCycloneDXUnsupported},
		{"unsupported type", strings.Replace(cycloneTestInput, `"type":"library"`, `"type":"file"`, 1), ErrCycloneDXUnsupported},
		{"version disagreement", strings.Replace(cycloneTestInput, `"version":"1.2.3+build"`, `"version":"1.2.4+build"`, 1), ErrCycloneDXUnsupported},
		{"namespace disagreement", strings.Replace(cycloneTestInput, `"group":"@sample"`, `"group":"@other"`, 1), ErrCycloneDXUnsupported},
		{"name disagreement", strings.Replace(cycloneTestInput, `"name":"web"`, `"name":"other"`, 1), ErrCycloneDXUnsupported},
		{"subject nested", strings.Replace(cycloneTestInput, `"name":"subject"`, `"name":"subject","components":[]`, 1), ErrCycloneDXUnsupported},
		{"library nested", strings.Replace(cycloneTestInput, `"name":"web"`, `"name":"web","components":[]`, 1), ErrCycloneDXUnsupported},
		{"services", strings.Replace(cycloneTestInput, `"dependencies":[]`, `"services":[]`, 1), ErrCycloneDXUnsupported},
		{"formulation", strings.Replace(cycloneTestInput, `"dependencies":[]`, `"formulation":[]`, 1), ErrCycloneDXUnsupported},
		{"duplicate normalized PyPI", cycloneTestInput[:len(cycloneTestInput)-len(cycloneTestEnd)] + "," + strings.Replace(cycloneTestPyPI, `"version":"1!2.0"`, `"version":"1!2.0.0"`, 1) + cycloneTestEnd, ErrCycloneDXUnsupported},
		{"oversized bytes", strings.Repeat(" ", cycloneMaxBytes+1), ErrCycloneDXLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ReadCycloneDX(strings.NewReader(tc.input))
			if rows != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %+v, %v; want no rows and %v", rows, err, tc.want)
			}
		})
	}
}

func TestReadCycloneDXRejectsUnsupportedURLs(t *testing.T) {
	for _, purl := range []string{
		"pkg:npm/@sample/web@1.2.3%2Bbuild",
		"pkg:npm/%2540sample/web@1.2.3%2Bbuild",
		"pkg:npm/%40sample%2Fweb@1.2.3%2Bbuild",
		"pkg:npm/%40sample/web@1.2.3+build",
		"pkg:npm/%40sample/web@1.2.3%20build",
		"pkg:npm/%40sample/web@1.2.3%252Bbuild",
		"pkg:npm/%40sample/web@1.2.3%2Bbuild#file",
		"pkg:npm/%40sample/web@1.2.3%2Bbuild?repository_url=https://example.invalid",
		"pkg:maven/%40sample/web@1.2.3",
		"pkg:npm/%40sample/web",
	} {
		raw := strings.Replace(cycloneTestInput, "pkg:npm/%40sample/web@1.2.3%2Bbuild", purl, 1)
		if rows, err := ReadCycloneDX(strings.NewReader(raw)); rows != nil || !errors.Is(err, ErrCycloneDXUnsupported) {
			t.Errorf("PURL %q returned %+v, %v", purl, rows, err)
		}
	}
}

func TestReadCycloneDXRowLimit(t *testing.T) {
	var raw strings.Builder
	raw.WriteString(cycloneTestStart)
	for i := range cycloneMaxRows + 1 {
		if i != 0 {
			raw.WriteByte(',')
		}
		fmt.Fprintf(&raw, `{"type":"library","name":"item-%[1]d","version":"1.0.0","purl":"pkg:npm/item-%[1]d@1.0.0"}`, i)
	}
	raw.WriteString(cycloneTestEnd)
	if rows, err := ReadCycloneDX(strings.NewReader(raw.String())); rows != nil || !errors.Is(err, ErrCycloneDXLimit) {
		t.Fatalf("too many rows returned %d rows, %v", len(rows), err)
	}
}

func FuzzReadCycloneDX(f *testing.F) {
	f.Add(cycloneTestInput)
	f.Add(cycloneTestEmpty)
	f.Add(cycloneTestInput + "{}")
	f.Add(strings.Replace(cycloneTestInput, "%40sample", "%2540sample", 1))
	f.Fuzz(func(t *testing.T, input string) {
		rows, err := ReadCycloneDX(strings.NewReader(input))
		if err != nil && rows != nil {
			t.Fatal("partial result from failed inventory")
		}
		for i, row := range rows {
			if row.Name == "" || row.Version == "" || row.Evidence != SBOM ||
				(row.Ecosystem != NPM && row.Ecosystem != PyPI) ||
				(i > 0 && rows[i-1].Locator >= row.Locator) {
				t.Fatalf("invalid or duplicate row: %+v", row)
			}
		}
	})
}
