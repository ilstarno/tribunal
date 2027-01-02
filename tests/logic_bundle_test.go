// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

const (
	logicBundleExample = "../examples/logic-review-bundle.json"
	logicConsultArg    = "--consult"
)

type testLogicCase struct {
	Family   string         `json:"family"`
	Trace    jsontext.Value `json:"trace"`
	MaxUnits *uint64        `json:"max_units,string,omitzero"`
}

type testLogicBundle struct {
	Version uint32          `json:"version"`
	Cases   []testLogicCase `json:"cases"`
}

func readLogicExample(t *testing.T) testLogicBundle {
	t.Helper()
	var bundle testLogicBundle
	if err := json.Unmarshal([]byte(read(t, logicBundleExample)), &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle
}

func encodeLogic(t *testing.T, bundle any) string {
	t.Helper()
	body, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestLogicBundleAllFamilies(t *testing.T) {
	bundle := readLogicExample(t)
	args := []string{reviewLogicCommand}
	raw := runOK(t, args, encodeLogic(t, bundle))
	var report struct {
		Evaluated      int `json:"evaluated_families"`
		NotSupplied    int `json:"not_supplied_families"`
		NotImplemented int `json:"not_implemented_families"`
		Families       []struct {
			Family  string `json:"family"`
			State   string `json:"state"`
			Outcome string `json:"outcome"`
		} `json:"families"`
	}
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatal(err)
	}
	if report.Evaluated != workflowTraceFamilyCount || report.NotSupplied != 0 || report.NotImplemented != workflowFamilyCount-workflowTraceFamilyCount || len(report.Families) != workflowFamilyCount {
		t.Fatal("invalid coverage counts")
	}
	want := map[string]string{"BL-04": "violation", "BL-05": "satisfied-in-trace", "BL-07": "violation", "BL-08": "inconclusive", "BL-09": "satisfied-in-trace", "BL-10": "not-observed", "BL-11": "satisfied-in-trace", "BL-16": "inconclusive", "BL-06": "satisfied-in-trace", "BL-15": "inconclusive"}
	for _, family := range report.Families {
		if expected, exists := want[family.Family]; exists {
			if family.State != "evaluated" || family.Outcome != expected {
				t.Fatalf("unexpected family %s: %s", family.Family, family.Outcome)
			}
		} else if family.State != "not-implemented" || family.Outcome != "" {
			t.Fatalf("invented outcome for %s", family.Family)
		}
	}
	for _, private := range []string{"warehouse.dispatch-prerequisites", "staff-a", "reservation-a", "payment.confirmed"} {
		if strings.Contains(raw, private) {
			t.Fatal("private trace value in report")
		}
	}
	slices.Reverse(bundle.Cases)
	if raw != runOK(t, args, encodeLogic(t, bundle)) {
		t.Fatal("bundle ordering changed report")
	}
	empty := runOK(t, args, `{"version":1,"cases":[]}`)
	if !strings.Contains(empty, `"not_supplied_families":10`) || strings.Contains(empty, `"outcome"`) {
		t.Fatal("missing evidence became a result")
	}
}

func TestLogicBundleInvalidInput(t *testing.T) {
	args := []string{reviewLogicCommand}
	full := readLogicExample(t)
	for _, bad := range []string{
		`{"version":1,"cases":null}`,
		`{"version":1,"cases":[{"family":"BL-01","trace":{}}]}`,
		`{"version":1,"cases":[{"family":"BL-08","trace":{}}]}`,
		`{"version":1,"cases":[{"family":"BL-08","trace":{},"max_units":null}]}`,
		`{"version":1,"cases":[{"family":"BL-10","trace":{"version":1,"history":"partial","events":[]},"max_units":null}]}`,
		`{"version":1,"cases":[{"family":"BL-10","trace":{"version":1,"history":"partial","events":[]},"max_units":"10"}]}`,
		`{"version":1,"version":1,"cases":[]}`,
		`{"version":1,"cases":[{"family":"BL-10","trace":{"version":1,"history":"partial","events":[],"claimed_outcome":"satisfied"}}]}`,
		encodeLogic(t, testLogicBundle{Version: 1, Cases: []testLogicCase{full.Cases[0], full.Cases[0]}}),
	} {
		runRejected(t, args, bad)
	}
}
