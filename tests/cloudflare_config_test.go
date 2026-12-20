// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

func TestCloudflareCLIRequiresExplicitZoneAndToken(t *testing.T) {
	const zone = "0123456789abcdef0123456789abcdef"
	const tokenEnv = "TRIBUNAL_CLOUDFLARE_API_TOKEN"
	const ambientToken = "fixture-ambient"
	t.Setenv(tokenEnv, "")
	t.Setenv("CLOUDFLARE_API_TOKEN", ambientToken)
	for _, tc := range []struct {
		target     string
		diagnostic string
	}{
		{"zone/other", "invalid Cloudflare zone ID"},
		{zone, "explicit Tribunal Cloudflare API token required"},
	} {
		var stdout, stderr bytes.Buffer
		code := cli.Run(t.Context(), []string{cloudflareZoneCommand, tc.target}, blockedInput{}, &stdout, &stderr)
		if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.diagnostic) ||
			strings.Contains(stderr.String(), tc.target) || strings.Contains(stderr.String(), ambientToken) {
			t.Fatalf("unexpected collector result: %d, %q, %q", code, &stdout, &stderr)
		}
	}
}
