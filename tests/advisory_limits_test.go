// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const limitsCatalog = `[{"id":"EXAMPLE-LIMIT","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"lib"},"versions":["3.0.0","4.0.0"],"ranges":[{"type":"SEMVER","events":[{"limit":"3.0.0"},{"introduced":"0"},{"limit":"2.0.0"}]}]}]}]`

func TestAdvisorySemverLimitsCLI(t *testing.T) {
	for _, tc := range []struct {
		version string
		basis   []string
	}{
		{"2.5.0", []string{"semver-range"}},
		{"3.0.0-rc.1", []string{"semver-range"}},
		{"3.0.0", []string{"listed-version"}},
		{"3.0.1", nil},
		{"4.0.0", []string{"listed-version"}},
	} {
		t.Run(tc.version, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, advisoryNPMFile, strings.Replace(advisoryNPMManifest, "1.2.3", tc.version, 1))
			args := []string{advisoryCommand, rangeOption, "npm", filepath.Join(root, advisoryNPMFile)}
			output := runOK(t, args, limitsCatalog)
			row := singleRangeReport(t, output).Results[0]
			if !row.HasCatalogEntry || row.RangesNotEvaluated {
				t.Fatal(output)
			}
			if tc.basis == nil {
				if len(row.Matches) != 0 {
					t.Fatal(output)
				}
			} else if len(row.Matches) != 1 || !slices.Equal(row.Matches[0].Basis, tc.basis) {
				t.Fatal(output)
			}
		})
	}
}
