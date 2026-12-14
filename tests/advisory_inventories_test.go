// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	jvmManifest = `# This is a Gradle generated file for dependency locking.
com.example:widget:1.2.3=runtimeClasspath,testRuntimeClasspath
com.example:widget:1.2.4=buildTools
empty=annotationProcessor
`
	pythonManifest   = "# curated dependency pins\nExample_.WIDGET==v01.2.0RC-1 # audited declaration\n"
	jvmAdvisories    = `[{"id":"EXAMPLE-1","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"Maven","name":"com.example:widget"},"versions":["1.2.3"]}]}]`
	pythonAdvisories = `[{"id":"EXAMPLE-1","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"PyPI","name":"Example__Widget"},"versions":["1.2rc1"]}]}]`
)

func TestGradleAdvisoriesWithIndependentConfigurations(t *testing.T) {
	root := t.TempDir()
	name := "gradle.lockfile"
	writeFixture(t, root, name, jvmManifest)
	args := []string{advisoryCommand, "gradle", filepath.Join(root, name)}
	got := runOK(t, args, jvmAdvisories)
	if got != runOK(t, args, jvmAdvisories) ||
		strings.Count(got, `"id":"EXAMPLE-1"`) != 1 ||
		strings.Count(got, `"evidence":"resolved"`) != 2 ||
		strings.Count(got, `"matches":[]`) != 1 {
		t.Fatal(got)
	}
	writeFixture(t, root, name, strings.Replace(jvmManifest, "1.2.4=buildTools", "1.2.4=runtimeClasspath", 1))
	runRejected(t, args, jvmAdvisories)
}

func TestPythonAdvisoriesUseDeclaredVersionIdentity(t *testing.T) {
	root := t.TempDir()
	name := "requirements.txt"
	writeFixture(t, root, name, pythonManifest)
	args := []string{advisoryCommand, "pypi", filepath.Join(root, name)}
	got := runOK(t, args, pythonAdvisories)
	if got != runOK(t, args, pythonAdvisories) ||
		!strings.Contains(got, `"name":"example-widget","version":"v01.2.0RC-1"`) ||
		!strings.Contains(got, `"evidence":"declared"`) ||
		!strings.Contains(got, `"id":"EXAMPLE-1"`) {
		t.Fatal(got)
	}
	for _, replacement := range []string{"v01.2.0RC-2", "v01.2.0RC-1+corp.1", "1!1.2rc1"} {
		writeFixture(t, root, name, strings.Replace(pythonManifest, "v01.2.0RC-1", replacement, 1))
		if got := runOK(t, args, pythonAdvisories); !strings.Contains(got, `"matches":[]`) {
			t.Fatal(got)
		}
	}
	writeFixture(t, root, name, strings.Replace(pythonManifest, "v01.2.0RC-1", "1.2.*", 1))
	runRejected(t, args, pythonAdvisories)
}
