// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const (
	qualityFixtureRoot    = "testdata/quality"
	qualityLabelsFile     = "workflow-labels.json"
	qualityTracePattern   = "workflow-%s.json"
	qualityFixtureVersion = 1
	qualityEvaluated      = "evaluated"
	qualityUnavailable    = "not-implemented"
)

type qualityExpectation struct {
	Outcome qualityLabel `json:"outcome"`
	Reason  string       `json:"reason"`
}

type qualityCorpus struct {
	Version int                                                            `json:"version"`
	Cohorts map[qualityLabel]map[workflowlogic.FamilyID]qualityExpectation `json:"cohorts"`
}

func TestWorkflowQualityCorpus(t *testing.T) {
	var corpus qualityCorpus
	if err := json.Unmarshal([]byte(read(t, filepath.Join(qualityFixtureRoot, qualityLabelsFile))),
		&corpus, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if corpus.Version != qualityFixtureVersion || len(corpus.Cohorts) != qualityOutcomeCount {
		t.Fatal("unexpected workflow quality corpus version or cohort count")
	}
	matrices := make(map[workflowlogic.FamilyID]qualityMatrix)
	for _, cohort := range []qualityLabel{qualityViolation, qualitySatisfied, qualityUncertain, qualityAbsent} {
		checkQualityCohort(t, cohort, corpus.Cohorts[cohort], matrices)
	}
	if len(matrices) != workflowTraceFamilyCount {
		t.Fatalf("measured %d implemented workflow families", len(matrices))
	}
	var total qualityMatrix
	families := make([]workflowlogic.FamilyID, 0, len(matrices))
	for family := range matrices {
		families = append(families, family)
	}
	slices.Sort(families)
	for _, family := range families {
		matrix := matrices[family]
		t.Logf("%s: %s", family, matrix.summary())
		for row := range matrix {
			if matrix.expected(row) != 1 || matrix[row][row] != 1 {
				t.Errorf("%s: missing or incorrect outcome in row %d", family, row)
			}
		}
		total.add(matrix)
	}
	t.Logf("synthetic workflow regression: %s; missing evaluators=%d; not a population estimate",
		total.summary(), workflowFamilyCount-workflowTraceFamilyCount)
}

func checkQualityCohort(t *testing.T, cohort qualityLabel, expected map[workflowlogic.FamilyID]qualityExpectation,
	matrices map[workflowlogic.FamilyID]qualityMatrix) {
	t.Helper()
	if len(expected) != workflowTraceFamilyCount {
		t.Fatalf("%s: incorrect label count", cohort)
	}
	input := read(t, filepath.Join(qualityFixtureRoot, fmt.Sprintf(qualityTracePattern, cohort)))
	raw := runOK(t, []string{reviewLogicCommand}, input)
	var report workflowlogic.BundleReport
	if err := json.Unmarshal([]byte(raw), &report, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if report.Version != qualityFixtureVersion || report.Evaluated != workflowTraceFamilyCount ||
		report.NotSupplied != 0 || report.NotImplemented != workflowFamilyCount-workflowTraceFamilyCount ||
		len(report.Families) != workflowFamilyCount {
		t.Fatal("missing or invented evaluator coverage in quality run")
	}
	seen := make(map[workflowlogic.FamilyID]bool)
	for _, row := range report.Families {
		if seen[row.Family] {
			t.Fatalf("%s: duplicate family %s", cohort, row.Family)
		}
		seen[row.Family] = true
		want, labeled := expected[row.Family]
		if !labeled {
			if string(row.State) != qualityUnavailable || len(row.Outcome) != 0 {
				t.Fatalf("%s: invented evidence for %s", cohort, row.Family)
			}
			continue
		}
		if want.Outcome != cohort || len(want.Reason) == 0 || string(row.State) != qualityEvaluated {
			t.Fatalf("%s: invalid label or missing evaluation for %s", cohort, row.Family)
		}
		matrix := matrices[row.Family]
		if !matrix.record(want.Outcome, qualityLabel(row.Outcome)) {
			t.Fatalf("%s: unsupported outcome for %s", cohort, row.Family)
		}
		matrices[row.Family] = matrix
		if qualityLabel(row.Outcome) != want.Outcome {
			t.Errorf("%s: %s got %s, expected %s: %s", cohort, row.Family, row.Outcome, want.Outcome, want.Reason)
		}
	}
	for family := range expected {
		if !seen[family] {
			t.Errorf("%s: missing family %s", cohort, family)
		}
	}
}
