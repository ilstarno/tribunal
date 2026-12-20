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
	lintInTotoStatementCommand = "lint-in-toto-statement"
	inTotoSubject              = `{"uri":"https://artifacts.invalid/private","digest":{"sha256":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}}`
	inTotoStatement            = `{"_type":"https://in-toto.io/Statement/v1","subject":[` + inTotoSubject + `,` + inTotoSubject + `],"predicateType":"https://fixture.invalid/Custom/v1","predicate":{"private":"ignore"}}`
	inTotoLintReport           = `{"version":1,"profile":"in-toto-statement-v1-sha256","subject_count":2,"assessment":"structure-only"}`
)

func TestInTotoStatementCLI(t *testing.T) {
	args := []string{lintInTotoStatementCommand}
	result := runOK(t, args, inTotoStatement)
	if strings.TrimSpace(result) != inTotoLintReport || result != runOK(t, args, inTotoStatement) {
		t.Fatalf("unexpected output: %q", result)
	}
	runRejected(t, args, inTotoStatement+" null")
}

func TestInTotoStatementRejectsArgumentsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	args := []string{lintInTotoStatementCommand, "statement.json"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
