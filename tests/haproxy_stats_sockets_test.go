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
	inspectHAProxyStatsSocketsCommand = "inspect-haproxy-stats-sockets"
	haProxyInput                      = "global\n stats socket /private/a.sock mode 0660 group app level admin\n stats socket /private/b.sock\n"
	haProxyOutput                     = `{"version":1,"profile":"haproxy-unix-stats-sockets","user":0,"operator":0,"admin":1,"not_stated":1,"assessment":"configuration-only"}`
)

func TestHAProxyStatsSocketsCLI(t *testing.T) {
	args := []string{inspectHAProxyStatsSocketsCommand}
	result := runOK(t, args, haProxyInput)
	if strings.TrimSpace(result) != haProxyOutput || result != runOK(t, args, haProxyInput) {
		t.Fatal(result)
	}
	runRejected(t, args, haProxyInput+"frontend unsupported")
}

func TestHAProxyStatsSocketsRefusesArgsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	if code := cli.Run(t.Context(), []string{inspectHAProxyStatsSocketsCommand, "GLOBAL.cfg"}, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
