// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

const (
	advisoryCommand   = "advisories"
	advisoryGoFile    = "go.mod"
	advisoryNPMFile   = "package-lock.json"
	advisoryCargoFile = "Cargo.lock"
	advisoryNuGetFile = "packages.lock.json"
	advisorySnapshot  = `[
{"id":"EXAMPLE-1","modified":"2026-01-01T00:00:00Z","aliases":["EXAMPLE-CVE"],"affected":[
{"package":{"ecosystem":"Go","name":"example.org/lib"},"versions":["1.2.3"],"ranges":[{"type":"SEMVER","events":[{"introduced":"1.0.0"},{"fixed":"2.0.0"}]}]},
{"package":{"ecosystem":"npm","name":"lib"},"versions":["1.2.3"]},
{"package":{"ecosystem":"crates.io","name":"demo"},"versions":["1.2.3"]},
{"package":{"ecosystem":"NuGet","name":"demo.lib"},"versions":["1.02.3.0-BETA.2+stamp"]}]},
{"id":"EXAMPLE-2","modified":"2026-01-01T00:00:00Z","withdrawn":"2026-02-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"lib"},"versions":["1.2.3"]}]}
]`
	advisoryGoManifest    = "module example.org/project\n\nrequire example.org/lib v1.2.3\n"
	advisoryNPMManifest   = `{"lockfileVersion":3,"packages":{"":{"name":"project"},"node_modules/lib":{"version":"1.2.3"}}}`
	advisoryCargoManifest = `version = 4

[[package]]
name = "example-local"
version = "0.1.0"
dependencies = [
 "demo",
]

[[package]]
name = "demo"
version = "1.2.3"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
`
	advisoryNuGetManifest = `{"version":1,"dependencies":{"net8.0":{"Demo.Lib":{"type":"Direct","requested":"[1.0.0, )","resolved":"1.2.3-beta.2","contentHash":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="}}}}`
)

func TestAdvisoriesExactMatchesAcrossEcosystems(t *testing.T) {
	for _, tc := range []struct {
		format, file, manifest, label string
		ranges                        bool
	}{
		{"go", advisoryGoFile, advisoryGoManifest, "declared", true},
		{"npm", advisoryNPMFile, advisoryNPMManifest, "resolved", false},
		{"cargo", advisoryCargoFile, advisoryCargoManifest, "resolved", false},
		{"nuget", advisoryNuGetFile, advisoryNuGetManifest, "resolved", false},
	} {
		t.Run(tc.format, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, tc.file, tc.manifest)
			args := []string{advisoryCommand, tc.format, filepath.Join(root, tc.file)}
			first := runOK(t, args, advisorySnapshot)
			if first != runOK(t, args, advisorySnapshot) {
				t.Fatal("output changed")
			}
			var result struct {
				Mode      string `json:"mode"`
				Digest    string `json:"snapshot_sha256"`
				Withdrawn int    `json:"withdrawn"`
				Results   []struct {
					Dependency struct {
						Evidence string `json:"evidence"`
					} `json:"dependency"`
					Matches []struct {
						ID      string   `json:"id"`
						Aliases []string `json:"aliases"`
					} `json:"matches"`
					Ranges bool `json:"ranges_not_evaluated"`
				} `json:"results"`
			}
			if err := json.Unmarshal([]byte(first), &result); err != nil {
				t.Fatal(err)
			}
			if result.Mode != "listed-versions-only" || len(result.Digest) != 64 || result.Withdrawn != 1 || len(result.Results) != 1 {
				t.Fatal(first)
			}
			row := result.Results[0]
			if row.Dependency.Evidence != tc.label || row.Ranges != tc.ranges || len(row.Matches) != 1 || row.Matches[0].ID != "EXAMPLE-1" || len(row.Matches[0].Aliases) != 1 {
				t.Fatal(first)
			}
		})
	}
}

func TestAdvisoriesDoesNotTreatAnUnexaminedRangeAsClean(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, advisoryGoFile, strings.Replace(advisoryGoManifest, "v1.2.3", "v1.2.4", 1))
	got := runOK(t, []string{advisoryCommand, "go", filepath.Join(root, advisoryGoFile)}, advisorySnapshot)
	for _, expected := range []string{`"matches":[]`, `"ranges_not_evaluated":true`, `"has_catalog_entry":true`} {
		if !strings.Contains(got, expected) {
			t.Fatal(got)
		}
	}
}

func TestAdvisoriesRejectsInvalidSnapshotsWithoutOutput(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, advisoryNPMFile, advisoryNPMManifest)
	args := []string{advisoryCommand, "npm", filepath.Join(root, advisoryNPMFile)}
	for _, input := range []string{
		"null", "[]",
		strings.Replace(advisorySnapshot, `"id":"EXAMPLE-2"`, `"id":"EXAMPLE-1"`, 1),
		strings.Replace(advisorySnapshot, `"id":"EXAMPLE-2"`, `"id":"first","id":"second"`, 1),
		strings.Replace(advisorySnapshot, "2026-02-01T00:00:00Z", "not-a-date", 1),
		strings.Repeat(" ", (8<<20)+1) + advisorySnapshot,
	} {
		runRejected(t, args, input)
	}
}

func TestAdvisoriesUseResolvedVersionsAndRejectUnsupportedLocks(t *testing.T) {
	for _, tc := range []struct {
		format, file, valid, before, after, unsupported string
	}{
		{"cargo", advisoryCargoFile, advisoryCargoManifest, `"1.2.3"`, `"1.2.4"`, strings.Replace(advisoryCargoManifest, "https://github.com/rust-lang/crates.io-index", "https://example.org/alternate", 1)},
		{"nuget", advisoryNuGetFile, advisoryNuGetManifest, `"1.2.3-beta.2"`, `"1.2.3-beta.3"`, strings.Replace(advisoryNuGetManifest, `"version":1`, `"version":999`, 1)},
	} {
		t.Run(tc.format, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, tc.file, strings.Replace(tc.valid, tc.before, tc.after, 1))
			args := []string{advisoryCommand, tc.format, filepath.Join(root, tc.file)}
			got := runOK(t, args, advisorySnapshot)
			for _, expected := range []string{`"matches":[]`, `"has_catalog_entry":true`} {
				if !strings.Contains(got, expected) {
					t.Fatal(got)
				}
			}
			writeFixture(t, root, tc.file, tc.unsupported)
			runRejected(t, args, advisorySnapshot)
		})
	}
}
