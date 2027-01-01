// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"path/filepath"
	"testing"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

func assertBundleCoverage(t *testing.T, family, example string) {
	t.Helper()
	raw := runOK(t, []string{reviewLogicCommand}, read(t, filepath.Join("..", example)))
	var result workflowlogic.BundleReport
	if err := json.Unmarshal([]byte(raw), &result, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if result.Evaluated != 1 || result.NotSupplied != workflowTraceFamilyCount-1 {
		t.Fatal("incorrect single-family example coverage")
	}
	for _, item := range result.Families {
		if string(item.Family) == family && string(item.Outcome) == string(qualityViolation) {
			return
		}
	}
	t.Fatalf("example lacks contradiction for %s", family)
}
