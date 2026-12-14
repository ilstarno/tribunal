// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const (
	sarifCommand     = "ingest-sarif"
	mixedLanguageLog = `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"fixture"}},"results":[
 {"ruleId":"python/check","message":{"text":"private fixture text"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/data%20reader.py"},"region":{"startLine":2}}}]},
 {"ruleId":"java:check","locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/Service.java"},"region":{"startLine":3}}}]},
 {"ruleId":"js.check","locations":[{"physicalLocation":{"artifactLocation":{"uri":"src/app.js"},"region":{"startLine":4}}}]}
 ]}]}`
)

func TestSARIFUsesTheSameReviewAcrossLanguages(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"src/data reader.py", "src/Service.java", "src/app.js"} {
		writeFixture(t, root, name, "synthetic fixture")
	}
	docket := runOK(t, []string{sarifCommand}, mixedLanguageLog)
	if strings.Contains(docket, "private fixture text") {
		t.Fatal(docket)
	}
	journal := filepath.Join(t.TempDir(), exampleName)
	report := runOK(t, []string{"verify", root, journal}, docket)
	if strings.Count(report, `"reference":"file-present"`) != 3 || !strings.Contains(report, `"verdict":"unverified"`) || !strings.Contains(report, "src/data reader.py") {
		t.Fatal(report)
	}
	if got := runOK(t, []string{"replay"}, read(t, journal)); got != report {
		t.Fatal(got)
	}
}

func TestSARIFDoesNotResolveExternalReferences(t *testing.T) {
	cases := []string{
		`"uri":"https://example.com/source.py"`,
		`"uri":"%2e%2e/outside.py"`,
		`"uri":"file:///tmp/outside.py"`,
		`"uri":"safe.py","uriBaseId":"checkout"`,
		`"index":0`,
		`"uri":"safe.py","uri":"repeat.py"`,
	}
	for _, location := range cases {
		raw := fmt.Sprintf(`{"version":"2.1.0","runs":[{"results":[{"ruleId":"fixture","locations":[{"physicalLocation":{"artifactLocation":{%s},"region":{"startLine":1}}}]}]}]}`, location)
		runRejected(t, []string{sarifCommand}, raw)
	}
}
