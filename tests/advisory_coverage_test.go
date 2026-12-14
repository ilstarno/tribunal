// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	coverageOption  = "--coverage"
	coverageLock    = `{"lockfileVersion":3,"packages":{"":{"name":"sample"},"node_modules/exact":{"version":"1.0.0"},"node_modules/parent/node_modules/exact":{"version":"1.0.0"},"node_modules/range":{"version":"2.0.0"},"node_modules/miss":{"version":"1.0.0"},"node_modules/none":{"version":"1.0.0"},"node_modules/withdrawn":{"version":"1.0.0"}}}`
	coverageCatalog = `[
{"id":"EXAMPLE-EXACT","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"exact"},"versions":["1.0.0"],"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"2.0.0"}]},{"type":"ECOSYSTEM","events":[{"introduced":"0"}]}]}]},
{"id":"EXAMPLE-RANGE","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"range"},"ranges":[{"type":"SEMVER","events":[{"introduced":"1.0.0"}]}]}]},
{"id":"EXAMPLE-MISS","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"miss"},"versions":["2.0.0"],"ranges":[{"type":"SEMVER","events":[{"introduced":"2.0.0"}]}]}]},
{"id":"EXAMPLE-WITHDRAWN","modified":"2026-01-01T00:00:00Z","withdrawn":"2026-01-02T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"withdrawn"},"versions":["1.0.0"]}]}
]`
)

type coverageFixture struct {
	InventoryRows          int `json:"inventory_rows"`
	NoCatalogEntry         int `json:"no_catalog_entry"`
	CatalogNoMatch         int `json:"catalog_no_match"`
	CatalogMatch           int `json:"catalog_match"`
	RangesNotEvaluated     int `json:"ranges_not_evaluated"`
	ListedVersionMatchRows int `json:"listed_version_match_rows"`
	SemverRangeMatchRows   int `json:"semver_range_match_rows"`
}

func TestAdvisoryCoverageModes(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, advisoryNPMFile, coverageLock)
	target := []string{"npm", filepath.Join(root, advisoryNPMFile)}
	for _, tc := range []struct {
		name     string
		options  []string
		version  int
		expected coverageFixture
	}{
		{"listed", []string{coverageOption}, 1, coverageFixture{6, 2, 2, 2, 4, 2, 0}},
		{"range first", []string{rangeOption, coverageOption}, 2, coverageFixture{6, 2, 1, 3, 2, 2, 3}},
		{"coverage first", []string{coverageOption, rangeOption}, 2, coverageFixture{6, 2, 1, 3, 2, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{advisoryCommand}, tc.options...)
			args = append(args, target...)
			output := runOK(t, args, coverageCatalog)
			var got struct {
				Version   int             `json:"version"`
				Withdrawn int             `json:"withdrawn"`
				Coverage  coverageFixture `json:"coverage"`
			}
			if err := json.Unmarshal([]byte(output), &got); err != nil || got.Version != tc.version ||
				got.Withdrawn != 1 || got.Coverage != tc.expected {
				t.Fatalf("%v: %s", err, output)
			}
		})
	}

	for _, options := range [][]string{nil, {rangeOption}} {
		args := append([]string{advisoryCommand}, options...)
		args = append(args, target...)
		if out := runOK(t, args, coverageCatalog); strings.Contains(out, `"coverage"`) {
			t.Fatal(out)
		}
	}

	for _, duplicate := range []string{rangeOption, coverageOption} {
		args := append([]string{advisoryCommand, duplicate, duplicate}, target...)
		var out bytes.Buffer
		if status := cli.Run(t.Context(), args, blockedInput{}, &out, io.Discard); status != 2 || out.Len() != 0 {
			t.Fatalf("duplicate option produced status %d and %q", status, out.String())
		}
	}
}

func TestAdvisoryCoverageEmptyInventory(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, advisoryNPMFile, `{"lockfileVersion":3,"packages":{"":{"name":"sample"}}}`)
	args := []string{advisoryCommand, coverageOption, "npm", filepath.Join(root, advisoryNPMFile)}
	output := runOK(t, args, coverageCatalog)
	var got struct {
		Coverage *coverageFixture `json:"coverage"`
	}
	if err := json.Unmarshal([]byte(output), &got); err != nil || got.Coverage == nil ||
		*got.Coverage != (coverageFixture{}) {
		t.Fatalf("%v: %s", err, output)
	}
}
