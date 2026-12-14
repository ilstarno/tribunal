// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps"
)

const (
	cycloneDXInventory = "cyclonedx"
	cycloneDXFile      = "bom.json"
	cycloneDXCanary    = "private-bom-metadata"
	cycloneDXInput     = `{
	"bomFormat":"CycloneDX","specVersion":"1.6","version":1,
	"metadata":{"component":{"type":"application","name":"private-bom-metadata"}},
	"components":[
		{"type":"library","group":"@fixture","name":"widget","version":"1.2.3","purl":"pkg:npm/%40fixture/widget@1.2.3"},
		{"type":"library","name":"Example_Pkg","version":"1.0.0rc1","purl":"pkg:pypi/example-pkg@1.0.0rc1"}
	]
}`
	cycloneDXSnapshot = `[
	{"id":"EXAMPLE-CDX","modified":"2026-01-01T00:00:00Z","affected":[
		{"package":{"ecosystem":"npm","name":"@fixture/widget"},"versions":["1.2.3"]}
	]},
	{"id":"EXAMPLE-PY","modified":"2026-01-01T00:00:00Z","affected":[
		{"package":{"ecosystem":"PyPI","name":"example.pkg"},"versions":["1.0rc1"]}
	]}
]`
)

func TestCycloneDXAdvisories(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, cycloneDXFile, cycloneDXInput)
	args := []string{advisoryCommand, coverageOption, cycloneDXInventory, filepath.Join(root, cycloneDXFile)}
	output := runOK(t, args, cycloneDXSnapshot)
	if strings.Contains(output, cycloneDXCanary) || output != runOK(t, args, cycloneDXSnapshot) {
		t.Fatal(output)
	}
	var report struct {
		Results []struct {
			Dependency deps.Dependency `json:"dependency"`
			Matches    []struct {
				ID string `json:"id"`
			} `json:"matches"`
		} `json:"results"`
		Coverage coverageFixture `json:"coverage"`
	}
	if err := json.Unmarshal([]byte(output), &report); err != nil || len(report.Results) != 2 ||
		report.Coverage.InventoryRows != 2 || report.Coverage.CatalogMatch != 2 {
		t.Fatalf("%v: %s", err, output)
	}
	ids := map[string]string{"@fixture/widget": "EXAMPLE-CDX", "example-pkg": "EXAMPLE-PY"}
	for _, row := range report.Results {
		if row.Dependency.Evidence != deps.SBOM || len(row.Matches) != 1 || row.Matches[0].ID != ids[row.Dependency.Name] {
			t.Fatal(output)
		}
		delete(ids, row.Dependency.Name)
	}
	if len(ids) != 0 {
		t.Fatal(output)
	}
}

func TestCycloneDXRejectsUnsupportedComponentWithoutReport(t *testing.T) {
	root := t.TempDir()
	invalid := strings.Replace(cycloneDXInput, "pkg:pypi/example-pkg@1.0.0rc1", "pkg:maven/example/example-pkg@1.0.0rc1", 1)
	writeFixture(t, root, cycloneDXFile, invalid)
	args := []string{advisoryCommand, cycloneDXInventory, filepath.Join(root, cycloneDXFile)}
	runRejected(t, args, cycloneDXSnapshot)
}
