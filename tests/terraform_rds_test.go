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
	rdsPrivateCommand = "check-terraform-rds-private"
	rdsAddress        = "module.orders.aws_db_instance.writer[0]"
	rdsPlan           = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"module.orders.aws_db_instance.writer[0]","mode":"managed","type":"aws_db_instance","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"publicly_accessible":false,"password":"synthetic-no-output"},"after_unknown":{"id":true}}}]}`
	rdsOutput         = `{"version":1,"control":"aws-rds-public-access-disabled","status":"`
	rdsSatisfied      = "satisfied"
	rdsViolation      = "violation"
	rdsIndeterminate  = "indeterminate"
)

func TestTerraformRDSDeclaredAccess(t *testing.T) {
	args := []string{rdsPrivateCommand, rdsAddress}
	for _, tc := range []struct{ name, old, new, status string }{
		{"known false", "", "", rdsSatisfied},
		{"known true", `"publicly_accessible":false`, `"publicly_accessible":true`, rdsViolation},
		{"no-op", `["create"]`, `["no-op"]`, rdsSatisfied},
		{"update", `["create"]`, `["update"]`, rdsSatisfied},
		{"missing", `"publicly_accessible":false,`, "", rdsIndeterminate},
		{"null", `"publicly_accessible":false`, `"publicly_accessible":null`, rdsIndeterminate},
		{"string", `"publicly_accessible":false`, `"publicly_accessible":"false"`, rdsIndeterminate},
		{"unknown overrides literal", `"id":true`, `"publicly_accessible":true`, rdsIndeterminate},
		{"unexpected mask shape", `{"id":true}`, `true`, rdsIndeterminate},
		{"malformed local mask", `"id":true`, `"publicly_accessible":{}`, rdsIndeterminate},
		{"incomplete", `"complete":true`, `"complete":false`, rdsIndeterminate},
		{"errored", `"errored":false`, `"errored":true`, rdsIndeterminate},
		{"wrong type", `"type":"aws_db_instance"`, `"type":"aws_rds_cluster"`, rdsIndeterminate},
		{"wrong provider", `hashicorp/aws`, `other/aws`, rdsIndeterminate},
		{"not managed", `"managed"`, `"data"`, rdsIndeterminate},
		{"wrong index", rdsAddress, `module.orders.aws_db_instance.writer[1]`, rdsIndeterminate},
		{"dupe address", `"mode":"managed"`, `"mode":"managed"},{"address":"module.orders.aws_db_instance.writer[0]","mode":"managed"`, rdsIndeterminate},
		{"delete", `["create"]`, `["delete"]`, rdsIndeterminate},
		{"replacement", `["create"]`, `["create","delete"]`, rdsIndeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := strings.Replace(rdsPlan, tc.old, tc.new, 1)
			got := strings.TrimSpace(runOK(t, args, content))
			if got != rdsOutput+tc.status+`"}` {
				t.Fatalf("unexpected result %q", got)
			}
		})
	}
}

func TestTerraformRDSInvalidInputNoReport(t *testing.T) {
	for _, raw := range []string{
		rdsPlan + `{}`,
		strings.Replace(rdsPlan, `"publicly_accessible":false`, `"publicly_accessible":true,"publicly_accessible":false`, 1),
		`[]`,
	} {
		var out, diagnostic bytes.Buffer
		if code := cli.Run(t.Context(), []string{rdsPrivateCommand, rdsAddress}, strings.NewReader(raw), &out, &diagnostic); code != 1 || out.Len() != 0 {
			t.Fatalf("code %d, output bytes %d", code, out.Len())
		}
	}
}
