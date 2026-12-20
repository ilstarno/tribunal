// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/xml"
	"path/filepath"
	"strings"
	"testing"
)

const ciReplayCommand = "replay-ci"

type ciSuite struct {
	XMLName  xml.Name `xml:"testsuite"`
	Tests    int      `xml:"tests,attr"`
	Failures int      `xml:"failures,attr"`
	Cases    []struct {
		Name    string `xml:"name,attr"`
		Failure *struct {
			Message string `xml:"message,attr"`
		} `xml:"failure"`
	} `xml:"testcase"`
}

func TestCIReplayRendersCandidateBudget(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", t.TempDir(), journal}, docket)
	data := read(t, journal)
	for _, tc := range []struct {
		budget, tap string
		failures    int
	}{
		{"2", "TAP version 14\n1..1\nok 1 - candidate budget\n", 0},
		{"0", "TAP version 14\n1..1\nnot ok 1 - candidate budget\n", 1},
	} {
		out := runOK(t, []string{ciReplayCommand, "junit", tc.budget}, data)
		var suite ciSuite
		if err := xml.Unmarshal([]byte(out), &suite); err != nil || suite.Tests != 1 || suite.Failures != tc.failures || len(suite.Cases) != 1 ||
			suite.Cases[0].Name != "candidate budget" || (suite.Cases[0].Failure != nil) != (tc.failures != 0) || strings.Contains(out, "a.go") {
			t.Fatalf("budget %s: unexpected JUnit report: %s", tc.budget, out)
		}
		if got := runOK(t, []string{ciReplayCommand, "tap", tc.budget}, data); got != tc.tap {
			t.Fatalf("budget %s: unexpected TAP report %q", tc.budget, got)
		}
	}
	prefix, _, _ := strings.Cut(data, "\n")
	for _, format := range []string{"junit", "tap"} {
		for _, invalid := range []string{"", prefix + "\n", data + "{}\n"} {
			runRejected(t, []string{ciReplayCommand, format, "0"}, invalid)
		}
	}
}
