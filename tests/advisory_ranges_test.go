// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	rangeOption  = "--semver"
	rangeCatalog = `[
{"id":"EXAMPLE-0","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"lib"},"versions":["0.0.0-rc.1"],"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.0"},{"introduced":"2.0.0"},{"fixed":"3.0.0"}]}]}]},
{"id":"EXAMPLE-1","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"lib"},"ranges":[{"type":"SEMVER","events":[{"introduced":"3.1.0"},{"last_affected":"3.2.0"}]}]}]},
{"id":"EXAMPLE-2","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"crates.io","name":"demo"},"ranges":[{"type":"SEMVER","events":[{"introduced":"1.2.2"},{"fixed":"1.3.0"}]}]}]}
]`
)

func TestAdvisorySemverRanges(t *testing.T) {
	cases := []struct {
		version, id string
		basis       []string
	}{
		{"0.0.0-rc.1", "EXAMPLE-0", []string{"listed-version", "semver-range"}},
		{"1.0.0-rc.1", "EXAMPLE-0", []string{"semver-range"}},
		{"1.0.0", "", nil},
		{"1.9.0", "", nil},
		{"2.0.0+build.1", "EXAMPLE-0", []string{"semver-range"}},
		{"3.0.0", "", nil},
		{"3.2.0", "EXAMPLE-1", []string{"semver-range"}},
		{"3.2.1", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.version, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, advisoryNPMFile, strings.Replace(advisoryNPMManifest, "1.2.3", tc.version, 1))
			path := filepath.Join(root, advisoryNPMFile)
			args := []string{advisoryCommand, rangeOption, "npm", path}
			first := runOK(t, args, rangeCatalog)
			if first != runOK(t, args, rangeCatalog) {
				t.Fatal("non-deterministic advisory report")
			}
			got := singleRangeReport(t, first)
			if !got.Results[0].HasCatalogEntry || got.Results[0].RangesNotEvaluated {
				t.Fatal(first)
			}
			matches := got.Results[0].Matches
			if tc.id == "" {
				if len(matches) != 0 {
					t.Fatal(first)
				}
			} else if len(matches) != 1 || matches[0].ID != tc.id || !slices.Equal(matches[0].Basis, tc.basis) {
				t.Fatal(first)
			}
		})
	}
}

func TestCargoRangeIsOptIn(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, advisoryCargoFile, advisoryCargoManifest)
	path := filepath.Join(root, advisoryCargoFile)
	base := runOK(t, []string{advisoryCommand, "cargo", path}, rangeCatalog)
	if !strings.Contains(base, `"version":1,"mode":"listed-versions-only"`) ||
		!strings.Contains(base, `"ranges_not_evaluated":true`) || strings.Contains(base, `"basis"`) ||
		!strings.Contains(base, `"matches":[]`) {
		t.Fatal(base)
	}
	output := runOK(t, []string{advisoryCommand, rangeOption, "cargo", path}, rangeCatalog)
	r := singleRangeReport(t, output).Results[0]
	if r.RangesNotEvaluated || len(r.Matches) != 1 || r.Matches[0].ID != "EXAMPLE-2" ||
		!slices.Equal(r.Matches[0].Basis, []string{"semver-range"}) {
		t.Fatal(output)
	}
}

func TestAdvisoryUnevaluatedRangesKeepExactEvidence(t *testing.T) {
	root := t.TempDir()
	const version = "0.0.0-rc.1"
	writeFixture(t, root, advisoryNPMFile, strings.Replace(advisoryNPMManifest, "1.2.3", version, 1))
	args := []string{advisoryCommand, rangeOption, "npm", filepath.Join(root, advisoryNPMFile)}
	for _, input := range []string{
		strings.Replace(rangeCatalog, `"SEMVER"`, `"ECOSYSTEM"`, 1),
		strings.Replace(rangeCatalog, `"SEMVER"`, `"GIT"`, 1),
		strings.Replace(rangeCatalog, `"SEMVER"`, `"FUTURE"`, 1),
		strings.Replace(rangeCatalog, `{"fixed":"1.0.0"}`, `{"limit":"1.0.0"}`, 1),
		strings.Replace(rangeCatalog, `{"introduced":"0"},{"fixed":"1.0.0"}`, `{"fixed":"1.0.0"},{"introduced":"0"}`, 1),
		strings.Replace(rangeCatalog, `{"introduced":"2.0.0"},{"fixed":"3.0.0"}`, `{"fixed":"3.0.0"},{"introduced":"2.0.0"}`, 1),
	} {
		output := runOK(t, args, input)
		got := singleRangeReport(t, output).Results[0]
		if !got.RangesNotEvaluated || len(got.Matches) != 1 || !slices.Equal(got.Matches[0].Basis, []string{"listed-version"}) {
			t.Fatal(output)
		}
	}
	for _, malformed := range []string{
		`{"introduced":"0","fixed":null}`,
		`{"introduced":null}`,
		`{"introduced":"0","introduced":"1.0.0"}`,
		`{"introduced":"00.0.0"}`,
		`{"introduced":"0","unknown":true}`,
		`{"fixed":"1.0.0"}`,
		`{"introduced":"1.0.0-01"}`,
	} {
		runRejected(t, args, strings.Replace(rangeCatalog, `{"introduced":"0"}`, malformed, 1))
	}
}

type rangeTestReport struct {
	Version int    `json:"version"`
	Mode    string `json:"mode"`
	Results []struct {
		HasCatalogEntry    bool `json:"has_catalog_entry"`
		RangesNotEvaluated bool `json:"ranges_not_evaluated"`
		Matches            []struct {
			ID    string   `json:"id"`
			Basis []string `json:"basis"`
		} `json:"matches"`
	} `json:"results"`
}

func singleRangeReport(t *testing.T, output string) rangeTestReport {
	t.Helper()
	var got rangeTestReport
	if err := json.Unmarshal([]byte(output), &got); err != nil || len(got.Results) != 1 ||
		got.Version != 2 || got.Mode != "listed-versions-and-semver" {
		t.Fatal(output)
	}
	return got
}
