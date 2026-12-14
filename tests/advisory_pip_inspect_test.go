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
	pipInspectCommand = "pip-inspect"
	pipInspectFile    = "installed.json"
	pipMetadataCanary = "never-serialize-environment-details"
	pipInspectFixture = `{
	"version":"1", "pip_version":"25.3",
	"installed":[
		{"metadata":{"metadata_version":"2.4","name":"Example_Pkg","version":"1.0.0rc1","description":"never-serialize-environment-details"},
		 "metadata_location":"/never-serialize-environment-details/example.dist-info",
		 "installer":"pip","requested":false},
		{"metadata":{"metadata_version":"2.4","name":"other-pkg","version":"1.0rc1+local"}}
	],
	"environment":{"python_version":"3.14","platform_release":"never-serialize-environment-details"}
}`
	pipInspectSnapshot = `[
	{"id":"EXAMPLE-PIP","modified":"2026-01-01T00:00:00Z","affected":[
		{"package":{"ecosystem":"PyPI","name":"example.pkg"},"versions":["1.0rc1"]},
		{"package":{"ecosystem":"PyPI","name":"other-pkg"},"versions":["1.0rc1"]}
	]}
]`
	pipDirectRecord = `"requested":false,"direct_url":{"url":"https://example.invalid/never-serialize-environment-details","archive_info":{}}`
)

func TestPipInspectAdvisories(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, pipInspectFile, pipInspectFixture)
	args := []string{advisoryCommand, coverageOption, pipInspectCommand, filepath.Join(root, pipInspectFile)}
	output := runOK(t, args, pipInspectSnapshot)
	if strings.Contains(output, pipMetadataCanary) || output != runOK(t, args, pipInspectSnapshot) {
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
	if err := json.Unmarshal([]byte(output), &report); err != nil || len(report.Results) != 2 {
		t.Fatalf("%v: %s", err, output)
	}
	matched, local := report.Results[0], report.Results[1]
	if matched.Dependency.Name != "example-pkg" || matched.Dependency.Evidence != deps.Observed ||
		len(matched.Matches) != 1 || matched.Matches[0].ID != "EXAMPLE-PIP" ||
		local.Dependency.Name != "other-pkg" || local.Dependency.Evidence != deps.Observed ||
		len(local.Matches) != 0 || report.Coverage.CatalogMatch != 1 || report.Coverage.CatalogNoMatch != 1 {
		t.Fatal(output)
	}
}

func TestPipInspectAtomicRejection(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, pipInspectFile, strings.Replace(pipInspectFixture, `"requested":false`, pipDirectRecord, 1))
	args := []string{advisoryCommand, pipInspectCommand, filepath.Join(root, pipInspectFile)}
	runRejected(t, args, pipInspectSnapshot)
}
