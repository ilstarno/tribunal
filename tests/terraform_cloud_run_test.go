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
	cloudRunPlanCommand     = "check-terraform-cloud-run-internal"
	cloudRunAddress         = "module.services.google_cloud_run_v2_service.orders[0]"
	cloudRunInternal        = `"INGRESS_TRAFFIC_INTERNAL_ONLY"`
	cloudRunExternalLB      = `"INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER"`
	cloudRunAll             = `"INGRESS_TRAFFIC_ALL"`
	cloudRunControlOutput   = `{"version":1,"control":"gcp-cloud-run-internal-ingress","status":"`
	cloudRunPlanPrefix      = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[`
	cloudRunManagedResource = `{"address":"` + cloudRunAddress + `","mode":"managed","type":"google_cloud_run_v2_service","provider_name":"registry.terraform.io/hashicorp/google","change":{"actions":["update"],"after":{"ingress":` + cloudRunInternal + `,"description":"synthetic-not-output"},"after_unknown":{"uri":true}}}`
	cloudRunPlan            = cloudRunPlanPrefix + cloudRunManagedResource + `]}`
	cloudRunSatisfied       = "satisfied"
	cloudRunViolation       = "violation"
	cloudRunIndeterminate   = "indeterminate"
)

func TestTerraformCloudRunInternalIngress(t *testing.T) {
	for _, tc := range []struct{ name, old, new, outcome string }{
		{"declared internal only", "", "", cloudRunSatisfied},
		{"declared external load balancer ingress", cloudRunInternal, cloudRunExternalLB, cloudRunViolation},
		{"declared all ingress", cloudRunInternal, cloudRunAll, cloudRunViolation},
		{"explicit unspecified is not internal", cloudRunInternal, `"INGRESS_TRAFFIC_UNSPECIFIED"`, cloudRunIndeterminate},
		{"future enum", cloudRunInternal, `"INGRESS_TRAFFIC_FUTURE"`, cloudRunIndeterminate},
		{"case is exact", cloudRunInternal, `"ingress_traffic_internal_only"`, cloudRunIndeterminate},
		{"missing ingress", `"ingress":` + cloudRunInternal + `,`, "", cloudRunIndeterminate},
		{"null ingress", cloudRunInternal, `null`, cloudRunIndeterminate},
		{"wrong ingress kind", cloudRunInternal, `true`, cloudRunIndeterminate},
		{"unknown masks internal", `"uri":true`, `"ingress":true`, cloudRunIndeterminate},
		{"unexpected local mask", `"uri":true`, `"ingress":{}`, cloudRunIndeterminate},
		{"root mask not object", `{"uri":true}`, `true`, cloudRunIndeterminate},
		{"other provider", `hashicorp/google`, `hashicorp/google-beta`, cloudRunIndeterminate},
		{"other resource type", `"type":"google_cloud_run_v2_service"`, `"type":"google_cloud_run_service"`, cloudRunIndeterminate},
		{"other resource index", cloudRunAddress, `module.services.google_cloud_run_v2_service.orders[1]`, cloudRunIndeterminate},
		{"not managed", `"managed"`, `"data"`, cloudRunIndeterminate},
		{"delete", `["update"]`, `["delete"]`, cloudRunIndeterminate},
		{"replacement", `["update"]`, `["delete","create"]`, cloudRunIndeterminate},
		{"incomplete", `"complete":true`, `"complete":false`, cloudRunIndeterminate},
		{"errored", `"errored":false`, `"errored":true`, cloudRunIndeterminate},
		{"deferred changes", `"complete":true`, `"complete":true,"deferred_changes":[{}]`, cloudRunIndeterminate},
		{"duplicate address", cloudRunManagedResource, cloudRunManagedResource + "," + cloudRunManagedResource, cloudRunIndeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := strings.Replace(cloudRunPlan, tc.old, tc.new, 1)
			got := runOK(t, []string{cloudRunPlanCommand, cloudRunAddress}, plan)
			if strings.TrimSpace(got) != cloudRunControlOutput+tc.outcome+`"}` {
				t.Fatalf("unexpected report: %q", got)
			}
		})
	}
}

func TestTerraformCloudRunSelectsOnlyRequestedService(t *testing.T) {
	neighbor := strings.Replace(cloudRunManagedResource, cloudRunAddress, "google_cloud_run_v2_service.neighbor", 1)
	requested := strings.Replace(cloudRunManagedResource, cloudRunInternal, cloudRunExternalLB, 1)
	got := runOK(t, []string{cloudRunPlanCommand, cloudRunAddress}, cloudRunPlanPrefix+neighbor+","+requested+`]}`)
	if strings.TrimSpace(got) != cloudRunControlOutput+cloudRunViolation+`"}` {
		t.Fatalf("unexpected report: %q", got)
	}
}

func TestTerraformCloudRunRejectsInvalidPlanWithoutReport(t *testing.T) {
	for _, plan := range []string{
		cloudRunPlan + `{}`,
		strings.Replace(cloudRunPlan, `"ingress":`+cloudRunInternal, `"ingress":`+cloudRunInternal+`,"ingress":null`, 1),
		`[]`,
	} {
		var out, stderr bytes.Buffer
		code := cli.Run(t.Context(), []string{cloudRunPlanCommand, cloudRunAddress}, strings.NewReader(plan), &out, &stderr)
		if code != 1 || out.Len() != 0 || strings.Contains(stderr.String(), "synthetic-not-output") {
			t.Fatalf("unexpected result %d with output %q and diagnostics %q", code, out.Bytes(), stderr.Bytes())
		}
	}
}

func FuzzTerraformCloudRunPlan(f *testing.F) {
	f.Add([]byte(cloudRunPlan))
	f.Add([]byte(strings.Replace(cloudRunPlan, cloudRunInternal, cloudRunExternalLB, 1)))
	f.Add([]byte(`{"format_version":"1.2"}`))
	f.Fuzz(func(t *testing.T, plan []byte) {
		var out, stderr bytes.Buffer
		code := cli.Run(t.Context(), []string{cloudRunPlanCommand, cloudRunAddress}, bytes.NewReader(plan), &out, &stderr)
		if code != 0 && out.Len() == 0 {
			return
		}
		got := out.String()
		switch got {
		case cloudRunControlOutput + cloudRunSatisfied + `"}`, cloudRunControlOutput + cloudRunViolation + `"}`, cloudRunControlOutput + cloudRunIndeterminate + `"}`:
			if code == 0 {
				return
			}
		}
		t.Fatalf("status %d emitted unexpected report: %q", code, got)
	})
}
