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
	albCommand = "check-terraform-alb-private"
	albAddress = "aws_lb.origin"
	albPlan    = `{"format_version":"1.2","complete":true,"errored":false,"variables":{"opaque":{"value":"never-echo-this"}},"resource_changes":[{"address":"aws_lb.origin","mode":"managed","type":"aws_lb","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"load_balancer_type":"application","internal":true},"after_unknown":{"id":true}}}]}`
	albOutput  = `{"version":1,"control":"aws-alb-internal-scheme","status":"`
)

func TestTerraformPrivateALB(t *testing.T) {
	args := []string{albCommand, albAddress}
	cases := []struct{ name, from, to, status string }{
		{"private", "", "", "satisfied"},
		{"public", `"internal":true`, `"internal":false`, "violation"},
		{"no op", `["create"]`, `["no-op"]`, "satisfied"},
		{"update", `["create"]`, `["update"]`, "satisfied"},
		{"replace", `["create"]`, `["delete","create"]`, "indeterminate"},
		{"non-application", `"application"`, `"network"`, "indeterminate"},
		{"missing type", `"load_balancer_type":"application",`, "", "indeterminate"},
		{"missing scheme", `,"internal":true`, "", "indeterminate"},
		{"invalid scheme type", `"internal":true`, `"internal":"true"`, "indeterminate"},
		{"null scheme", `"internal":true`, `"internal":null`, "indeterminate"},
		{"conflicting type", `"id":true`, `"load_balancer_type":true`, "indeterminate"},
		{"conflicting scheme", `"id":true`, `"internal":true`, "indeterminate"},
		{"incomplete plan", `"complete":true`, `"complete":false`, "indeterminate"},
		{"wrong provider", `hashicorp/aws`, `other/aws`, "indeterminate"},
		{"wrong address", albAddress, albAddress + "2", "indeterminate"},
		{"wrong mode", `"managed"`, `"data"`, "indeterminate"},
		{"duplicate target", `"mode":"managed"`, `"mode":"managed"},{"address":"aws_lb.origin","mode":"managed"`, "indeterminate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(albPlan, tc.from, tc.to, 1)
			if got := strings.TrimSpace(runOK(t, args, input)); got != albOutput+tc.status+`"}` {
				t.Fatalf("result = %q", got)
			}
		})
	}
}

func TestTerraformPrivateALBMalformed(t *testing.T) {
	args := []string{albCommand, albAddress}
	for _, input := range []string{albPlan + "{}", `{"ignored":{"x":true,"x":false}}`, "{\"x\":\"\xff\"}"} {
		var out, stderr bytes.Buffer
		if code := cli.Run(t.Context(), args, strings.NewReader(input), &out, &stderr); code == 0 || out.Len() != 0 {
			t.Fatalf("malformed input accepted: code %d, output bytes %d", code, out.Len())
		}
	}
}
