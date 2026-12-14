// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	mavenTreeFormat  = "maven-tree"
	mavenTreeFile    = "dependency-tree.json"
	mavenTreeFixture = `{
  "groupId":"com.example","artifactId":"project","version":"1.0.0","type":"pom","scope":"","classifier":"","optional":"false",
  "children":[
    {"groupId":"com.example","artifactId":"widget","version":"1.2.3","type":"jar","scope":"compile","classifier":"","optional":"false","children":[
       {"groupId":"com.example","artifactId":"utility","version":"0.27ea0","type":"jar","scope":"runtime","classifier":"","optional":"true"}
    ]},
    {"groupId":"com.example","artifactId":"utility","version":"0.27ea0","type":"jar","scope":"runtime","classifier":"","optional":"true"}
  ]
}`
	mavenTreeSnapshot = `[
{"id":"EXAMPLE-DEPENDENCY","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"Maven","name":"com.example:widget"},"versions":["1.2.3"]}]},
{"id":"EXAMPLE-TRANSITIVE","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"Maven","name":"com.example:utility"},"versions":["0.27ea0"]}]},
{"id":"EXAMPLE-ROOT","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"Maven","name":"com.example:project"},"versions":["1.0.0"]}]},
{"id":"EXAMPLE-NEARBY","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"Maven","name":"com.example:widget"},"versions":["1.2.4"]}]}
]`
)

func TestMavenTreeAdvisoriesUseResolvedTree(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, mavenTreeFile)
	writeFixture(t, root, mavenTreeFile, mavenTreeFixture)
	args := []string{advisoryCommand, mavenTreeFormat, path}
	report := runOK(t, args, mavenTreeSnapshot)
	if report != runOK(t, args, mavenTreeSnapshot) ||
		strings.Count(report, `"evidence":"resolved"`) != 2 ||
		strings.Count(report, "EXAMPLE-TRANSITIVE") != 1 ||
		!strings.Contains(report, "EXAMPLE-DEPENDENCY") ||
		strings.Contains(report, "EXAMPLE-ROOT") ||
		strings.Contains(report, "EXAMPLE-NEARBY") {
		t.Fatal(report)
	}
}

func TestMavenTreeAdvisoriesRejectAmbiguousInput(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, mavenTreeFile)
	args := []string{advisoryCommand, mavenTreeFormat, path}
	for _, malformed := range []string{
		strings.Replace(mavenTreeFixture, `"version":"0.27ea0"`, `"version":"[0.26,1.0)"`, 1),
		strings.Replace(mavenTreeFixture, `"scope":"runtime"`, `"scope":"system"`, 1),
		strings.Replace(mavenTreeFixture, `"scope":"runtime"`, `"scope":"runtime","omitted":true`, 1),
		strings.Replace(mavenTreeFixture, `"scope":"runtime"`, `"scope":"runtime","scope":"runtime"`, 1),
		strings.Replace(mavenTreeFixture, `"optional":"true"`, `"optional":true`, 1),
		mavenTreeFixture + mavenTreeFixture,
	} {
		writeFixture(t, root, mavenTreeFile, malformed)
		runRejected(t, args, mavenTreeSnapshot)
	}
}
