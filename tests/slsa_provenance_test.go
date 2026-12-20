// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	lintSLSAProvenanceCommand = "lint-slsa-provenance"
	slsaProvenanceInputPath   = "testdata/slsa-provenance.json"
	slsaProvenanceOutput      = `{"version":1,"profile":"slsa-build-provenance-v1-sha256","subject_count":1,"assessment":"structure-only"}`
)

func TestSLSAProvenanceCLI(t *testing.T) {
	fixture, err := os.ReadFile(slsaProvenanceInputPath)
	if err != nil {
		t.Fatal(err)
	}
	input := string(fixture)
	args := []string{lintSLSAProvenanceCommand}
	result := runOK(t, args, input)
	if strings.TrimSpace(result) != slsaProvenanceOutput || result != runOK(t, args, input) {
		t.Fatal(result)
	}
	runRejected(t, args, input+" {}")
}

func TestSLSAProvenanceRejectsArgumentsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	args := []string{lintSLSAProvenanceCommand, "statement.json"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
