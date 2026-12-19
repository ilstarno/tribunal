//go:build (!linux && !windows) || (!amd64 && !arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	portableScopedWalk  = "scan-scope"
	portableScopedFiles = "scan-files"
	scopeUnsupported    = "tribunal: strict checkout scope is available on Linux and Windows amd64 or arm64\n"
	scopeFailureExit    = 1
)

func TestScopedCommandsRefuseUnsupportedPlatformsBeforeInput(t *testing.T) {
	for _, command := range []string{portableScopedWalk, portableScopedFiles} {
		t.Run(command, func(t *testing.T) {
			var out, stderr bytes.Buffer
			input := strings.NewReader("input must remain unread")
			wantBytes := input.Len()
			status := cli.Run(t.Context(), []string{command, t.TempDir()}, input, &out, &stderr)
			if status != scopeFailureExit || out.Len() != 0 || stderr.String() != scopeUnsupported || input.Len() != wantBytes {
				t.Fatalf("status %d, stdout %q, stderr %q, unread bytes %d", status, out.String(), stderr.String(), input.Len())
			}
		})
	}
}

func TestScopedSelectionPreservesCancellationOnUnsupportedPlatforms(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, stderr bytes.Buffer
	status := cli.Run(ctx, []string{portableScopedFiles, t.TempDir()}, blockedInput{}, &out, &stderr)
	if status != scopeFailureExit || out.Len() != 0 || !strings.Contains(stderr.String(), context.Canceled.Error()) {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out.String(), stderr.String())
	}
}
