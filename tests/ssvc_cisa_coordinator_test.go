// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	ssvcCISACoordinatorCommand = "ssvc-cisa-coordinator"
	ssvcInput                  = `{"exploitation":"none","automatable":"no","technical_impact":"total","mission_and_well_being_impact":"high"}`
	ssvcOutput                 = `{"version":1,"profile":"cisa-coordinator-2.0.3","decision":"track*","basis":"caller-declared"}`
)

func TestSSVCCISACoordinatorCLI(t *testing.T) {
	args := []string{ssvcCISACoordinatorCommand}
	result := runOK(t, args, ssvcInput)
	if strings.TrimSpace(result) != ssvcOutput || result != runOK(t, args, ssvcInput) {
		t.Fatal(result)
	}
	runRejected(t, args, ssvcInput+" {}")
}

func TestSSVCCISACoordinatorRejectsArgumentsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	args := []string{ssvcCISACoordinatorCommand, "input.json"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
