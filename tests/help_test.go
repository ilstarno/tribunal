// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	helpOption       = "--help"
	usagePrefix      = "usage: tribunal "
	helpSuccess      = 0
	helpWriteFailure = 1
	helpUsageError   = 2
)

func TestTopLevelHelp(t *testing.T) {
	var out, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{helpOption}, blockedInput{}, &out, &stderr)
	if code != helpSuccess || stderr.Len() != 0 || !strings.HasPrefix(out.String(), usagePrefix) {
		t.Fatalf("status %d, stdout %q, stderr %q", code, &out, &stderr)
	}

	for _, args := range [][]string{nil, {helpOption, "unexpected"}, {"missing-command"}} {
		out.Reset()
		stderr.Reset()
		code := cli.Run(t.Context(), args, blockedInput{}, &out, &stderr)
		if code != helpUsageError || out.Len() != 0 || !strings.HasPrefix(stderr.String(), usagePrefix) {
			t.Fatalf("args %v: status %d, stdout %q, stderr %q", args, code, &out, &stderr)
		}
	}
}

type shortHelpWriter struct{}

func (shortHelpWriter) Write([]byte) (int, error) { return 0, nil }

func TestHelpRejectsShortWrite(t *testing.T) {
	var stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{helpOption}, blockedInput{}, shortHelpWriter{}, &stderr)
	if code != helpWriteFailure || !strings.Contains(stderr.String(), io.ErrShortWrite.Error()) {
		t.Fatalf("status %d, stderr %q", code, &stderr)
	}
}
