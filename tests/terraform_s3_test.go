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
	s3Command = "check-terraform-s3"
	s3Address = "aws_s3_bucket_public_access_block.example"
	s3Plan    = `{"format_version":"1.2","complete":true,"errored":false,"variables":{"opaque":{"value":"never-echo-this"}},"resource_changes":[{"address":"aws_s3_bucket_public_access_block.example","mode":"managed","type":"aws_s3_bucket_public_access_block","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"block_public_acls":true,"block_public_policy":true,"ignore_public_acls":true,"restrict_public_buckets":true},"after_unknown":{"id":true}}}]}`
	s3Output  = `{"version":1,"control":"aws-s3-bucket-public-access-block","status":"`
)

func TestTerraformS3Plan(t *testing.T) {
	args := []string{s3Command, s3Address}
	cases := []struct{ name, from, to, status string }{
		{"all known", "", "", "satisfied"},
		{"explicit false", `"block_public_acls":true`, `"block_public_acls":false`, "violation"},
		{"unknown flag", `"id":true`, `"block_public_acls":true`, "indeterminate"},
		{"missing flag", `"block_public_acls":true,`, ` `, "indeterminate"},
		{"incomplete", `"complete":true`, `"complete":false`, "indeterminate"},
		{"errored", `"errored":false`, `"errored":true`, "indeterminate"},
		{"deferred", `"resource_changes":`, `"deferred_changes":[{}],"resource_changes":`, "indeterminate"},
		{"nullable deferred", `"resource_changes":`, `"deferred_changes":null,"resource_changes":`, "indeterminate"},
		{"unknown object", `{"id":true}`, `true`, "indeterminate"},
		{"null mask", `{"id":true}`, `null`, "indeterminate"},
		{"deposed", `"provider_name":`, `"deposed":"old","provider_name":`, "indeterminate"},
		{"wrong provider", "hashicorp/aws", "other/aws", "indeterminate"},
		{"wrong mode", "managed", "data", "indeterminate"},
		{"wrong address", s3Address, s3Address + "2", "indeterminate"},
		{"replace", `["create"]`, `["create","delete"]`, "indeterminate"},
		{"duplicate target", `"mode":"managed"`, `"mode":"managed"},{"address":"aws_s3_bucket_public_access_block.example","mode":"managed"`, "indeterminate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(s3Plan, tc.from, tc.to, 1)
			if got := strings.TrimSpace(runOK(t, args, input)); got != s3Output+tc.status+`"}` {
				t.Fatalf("result = %q", got)
			}
		})
	}
}

func TestTerraformS3Malformed(t *testing.T) {
	args := []string{s3Command, s3Address}
	for _, input := range []string{s3Plan + "{}", `{"ignored":{"x":true,"x":false}}`, "{\"x\":\"\xff\"}", strings.Repeat(" ", 8<<20+1)} {
		var out, stderr bytes.Buffer
		if code := cli.Run(t.Context(), args, strings.NewReader(input), &out, &stderr); code == 0 || out.Len() != 0 {
			t.Fatalf("malformed input accepted: code %d, output bytes %d", code, out.Len())
		}
	}
}
