// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

func TestGCSConfigurationCLIRejectsUnscopedRequests(t *testing.T) {
	const (
		bucket   = "fixture-bucket"
		project  = "123456789"
		tokenEnv = "TRIBUNAL_GCP_ACCESS_TOKEN"
		certEnv  = "GOOGLE_API_USE_CLIENT_CERTIFICATE"
	)
	t.Setenv(tokenEnv, "")
	for _, args := range [][]string{
		{gcsBucketCommand, "bucket/other", project},
		{gcsBucketCommand, bucket, "zero"},
		{gcsBucketCommand, bucket, "0"},
		{gcsBucketCommand, bucket, "0123456789"},
		{gcsBucketCommand, bucket, project},
	} {
		var stdout, stderr bytes.Buffer
		code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr)
		if code != 1 || stdout.Len() != 0 || strings.Contains(stderr.String(), bucket) || strings.Contains(stderr.String(), project) {
			t.Fatalf("unscoped request got exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
		}
	}

	t.Setenv(tokenEnv, "fixture-token")
	t.Setenv(certEnv, "TRUE")
	var stdout, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{gcsBucketCommand, bucket, project}, blockedInput{}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || strings.Contains(stderr.String(), "fixture-token") {
		t.Fatalf("ambient certificate request got exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}
