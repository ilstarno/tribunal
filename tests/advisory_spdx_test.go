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
	spdxFormat      = "spdx"
	spdxFilename    = "fixture.spdx.json"
	spdxPrivateName = "not-exported"
	spdxInput       = `{
		"spdxVersion":"SPDX-2.3",
		"dataLicense":"CC0-1.0",
		"SPDXID":"SPDXRef-DOCUMENT",
		"name":"fixture",
		"documentNamespace":"https://example.invalid/spdx/fixture",
		"creationInfo":{"created":"2026-01-01T00:00:00Z","creators":["Tool: inventory-fixture"]},
		"packages":[
			{"SPDXID":"SPDXRef-Widget","name":"not-exported","downloadLocation":"NOASSERTION","filesAnalyzed":false,
			 "versionInfo":"1.2.3","externalRefs":[{"referenceCategory":"PACKAGE-MANAGER","referenceType":"purl","referenceLocator":"pkg:npm/%40fixture/widget@1.2.3"}]},
			{"SPDXID":"SPDXRef-Python","name":"example","downloadLocation":"NOASSERTION","filesAnalyzed":false,
			 "externalRefs":[{"referenceCategory":"PACKAGE-MANAGER","referenceType":"purl","referenceLocator":"pkg:pypi/example-pkg@1.0.0rc1"}]},
			{"SPDXID":"SPDXRef-Other","name":"other","downloadLocation":"NOASSERTION","filesAnalyzed":false,
			 "externalRefs":[{"referenceCategory":"PACKAGE-MANAGER","referenceType":"purl","referenceLocator":"pkg:maven/example/other@1.2.3"}]},
			{"SPDXID":"SPDXRef-Root","name":"fixture","downloadLocation":"NOASSERTION","filesAnalyzed":false}
		],
		"relationships":[{"spdxElementId":"SPDXRef-DOCUMENT","relationshipType":"DESCRIBES","relatedSpdxElement":"SPDXRef-Root"}]
	}`
)

func TestSPDXAdvisories(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, spdxFilename, spdxInput)
	args := []string{advisoryCommand, coverageOption, spdxFormat, filepath.Join(root, spdxFilename)}
	output := runOK(t, args, cycloneDXSnapshot)
	if strings.Contains(output, spdxPrivateName) || strings.Contains(output, "example.invalid") ||
		output != runOK(t, args, cycloneDXSnapshot) {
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
	want := map[string]string{"@fixture/widget": "EXAMPLE-CDX", "example-pkg": "EXAMPLE-PY"}
	for _, row := range report.Results {
		if row.Dependency.Evidence != deps.SBOM || len(row.Matches) != 1 || row.Matches[0].ID != want[row.Dependency.Name] {
			t.Fatal(output)
		}
		delete(want, row.Dependency.Name)
	}
}

func TestSPDXRejectsAmbiguityBeforeOutput(t *testing.T) {
	cases := map[string]string{
		"other version":          strings.Replace(spdxInput, "SPDX-2.3", "SPDX-2.2", 1),
		"wrong version":          strings.Replace(spdxInput, `"versionInfo":"1.2.3"`, `"versionInfo":"2.0.0"`, 1),
		"null version":           strings.Replace(spdxInput, `"versionInfo":"1.2.3"`, `"versionInfo":null`, 1),
		"duplicate IDs":          strings.Replace(spdxInput, "SPDXRef-Python", "SPDXRef-Widget", 1),
		"duplicate ignored keys": strings.Replace(spdxInput, `"name":"fixture"`, `"name":"fixture","name":"fixture"`, 1),
		"qualified URL":          strings.Replace(spdxInput, "widget@1.2.3", "widget@1.2.3?repository_url=https://example.invalid", 1),
		"conflicting refs":       strings.Replace(spdxInput, `"referenceLocator":"pkg:npm/%40fixture/widget@1.2.3"}`, `"referenceLocator":"pkg:npm/%40fixture/widget@1.2.3"},{"referenceCategory":"PACKAGE-MANAGER","referenceType":"purl","referenceLocator":"pkg:npm/different@1.2.3"}`, 1),
		"trailing data":          spdxInput + "{}",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, spdxFilename, input)
			runRejected(t, []string{advisoryCommand, spdxFormat, filepath.Join(root, spdxFilename)}, cycloneDXSnapshot)
		})
	}
}
