// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	replaySonarCommand      = "replay-sonar"
	sonarPath               = "src/a b#%e\u0301.go"
	sonarOtherPath          = "src/東京.java"
	sonarPrivateSource      = "not included in exported candidate reports"
	sonarCandidateMessage   = "Unverified review candidate"
	sonarDocket             = `{"findings":[{"rule":"z-rule","path":"src/東京.java","line":7},{"rule":"a-rule","path":"src/東京.java","line":2},{"rule":"z-rule","path":"src/a b#%e\u0301.go","line":3}]}`
	sonarEmptyDocket        = `{"findings":[]}`
	sonarLineOverflowDocket = `{"findings":[{"rule":"test","path":"src/東京.java","line":2147483648}]}`
)

type sonarTestReport struct {
	Rules []struct {
		ID                 string `json:"id"`
		Name               string `json:"name"`
		Description        string `json:"description"`
		Engine             string `json:"engineId"`
		CleanCodeAttribute string `json:"cleanCodeAttribute"`
		Type               string `json:"type"`
		Severity           string `json:"severity"`
		Impacts            []struct {
			Quality  string `json:"softwareQuality"`
			Severity string `json:"severity"`
		} `json:"impacts"`
	} `json:"rules"`
	Issues []struct {
		Rule            string `json:"ruleId"`
		PrimaryLocation struct {
			Path    string `json:"filePath"`
			Message string `json:"message"`
			Range   struct {
				StartLine int32 `json:"startLine"`
			} `json:"textRange"`
		} `json:"primaryLocation"`
	} `json:"issues"`
}

func TestSonarExportPreservesOnlyReviewCoordinates(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, sonarPath, sonarPrivateSource)
	writeFixture(t, root, sonarOtherPath, sonarPrivateSource)
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", root, journal}, sonarDocket)
	log := read(t, journal)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	args := []string{replaySonarCommand}
	out := runOK(t, args, log)
	if out != runOK(t, args, log) || strings.Contains(out, sonarPrivateSource) || strings.Contains(out, root) {
		t.Fatal(out)
	}
	var report sonarTestReport
	if err := json.Unmarshal([]byte(out), &report, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if len(report.Rules) != 2 || report.Rules[0].ID != "a-rule" || report.Rules[1].ID != "z-rule" {
		t.Fatal(out)
	}
	for _, rule := range report.Rules {
		if rule.Name != sonarCandidateMessage || rule.Description == "" || rule.Engine != "tribunal" ||
			rule.CleanCodeAttribute != "CONVENTIONAL" || rule.Type != "CODE_SMELL" || rule.Severity != "INFO" ||
			len(rule.Impacts) != 1 || rule.Impacts[0].Quality != "MAINTAINABILITY" || rule.Impacts[0].Severity != "INFO" {
			t.Fatal(out)
		}
	}
	want := []struct {
		rule, path string
		line       int32
	}{
		{"z-rule", sonarPath, 3}, {"a-rule", sonarOtherPath, 2}, {"z-rule", sonarOtherPath, 7},
	}
	if len(report.Issues) != len(want) {
		t.Fatal(out)
	}
	for index, issue := range report.Issues {
		location := issue.PrimaryLocation
		if issue.Rule != want[index].rule || location.Path != want[index].path || location.Range.StartLine != want[index].line ||
			location.Message != sonarCandidateMessage {
			t.Fatal(out)
		}
	}
}

func TestSonarExportEmptyAndInvalidReplay(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", t.TempDir(), journal}, sonarEmptyDocket)
	log := read(t, journal)
	args := []string{replaySonarCommand}
	if got := strings.TrimSpace(runOK(t, args, log)); got != `{"rules":[],"issues":[]}` {
		t.Fatal(got)
	}
	first, _, _ := strings.Cut(log, "\n")
	for _, invalid := range []string{"", first + "\n", log[:len(log)-1], log + "{}\n"} {
		runRejected(t, args, invalid)
	}
	overflow := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", t.TempDir(), overflow}, sonarLineOverflowDocket)
	runRejected(t, args, read(t, overflow))
}
