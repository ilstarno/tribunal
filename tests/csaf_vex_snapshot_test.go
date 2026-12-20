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
	inspectCSAFVEXCommand = "inspect-csaf-vex"
	csafVEXInputPath      = "testdata/csaf-vex.json"
	csafVEXOutput         = `{"version":1,"format":"csaf-vex-2.0","vulnerability_count":2,"declared_status_counts":{"fixed":1,"known_affected":1,"known_not_affected":3,"under_investigation":1},"verification":"unverified"}`
)

func TestCSAFVEXSnapshotCLI(t *testing.T) {
	fixture, err := os.ReadFile(csafVEXInputPath)
	if err != nil {
		t.Fatal(err)
	}
	input := string(fixture)
	args := []string{inspectCSAFVEXCommand}
	result := runOK(t, args, input)
	if strings.TrimSpace(result) != csafVEXOutput || result != runOK(t, args, input) {
		t.Fatal(result)
	}
	runRejected(t, args, input+" {}")
}

func TestCSAFVEXSnapshotRejectsArgumentsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	args := []string{inspectCSAFVEXCommand, "document.json"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
