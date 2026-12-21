// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"bytes"
	"encoding/json/v2"
	"strings"
	"testing"
)

const (
	ec2Address        = "module.compute.aws_instance.worker[0]"
	ec2PlanPrefix     = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[`
	ec2PlanSuffix     = `]}`
	ec2ResourcePrefix = `{"address":"` + ec2Address + `","mode":"managed","type":"` + ec2InstanceType +
		`","provider_name":"` + awsProvider + `","change":{"actions":["create"],"after":`
	ec2UnknownPrefix  = `,"after_unknown":`
	ec2ResourceSuffix = `}}`
	ec2RequiredValue  = `{"metadata_options":[{"http_endpoint":"enabled","http_tokens":"required","http_protocol_ipv6":"disabled"}]}`
	ec2OptionalValue  = `{"metadata_options":[{"http_endpoint":"enabled","http_tokens":"optional"}]}`
	ec2DisabledValue  = `{"metadata_options":[{"http_endpoint":"disabled"}]}`
	ec2KnownMask      = `{"metadata_options":[{}],"id":true}`
	ec2EmptyMask      = `{}`
	ec2MaskedTokens   = `{"metadata_options":[{"http_tokens":true}]}`
	ec2MaskedEndpoint = `{"metadata_options":[{"http_endpoint":true}]}`
	ec2MaskedBlock    = `{"metadata_options":true}`
	ec2Resource       = ec2ResourcePrefix + ec2RequiredValue + ec2UnknownPrefix + ec2KnownMask + ec2ResourceSuffix
	ec2Plan           = ec2PlanPrefix + ec2Resource + ec2PlanSuffix
	ec2ReportPrefix   = `{"version":1,"control":"` + ec2MetadataControl + `","status":"`
	ec2ReportSuffix   = `"}`
)

func TestEC2MetadataPlanStatuses(t *testing.T) {
	for _, tc := range []struct {
		name, values, mask string
		want               status
	}{
		{"enabled and required", ec2RequiredValue, ec2KnownMask, satisfied},
		{"root omits known block", ec2RequiredValue, ec2EmptyMask, satisfied},
		{"enabled and optional", ec2OptionalValue, ec2KnownMask, violation},
		{"disabled no tokens", ec2DisabledValue, ec2EmptyMask, satisfied},
		{"disabled does not require tokens", ec2DisabledValue, ec2MaskedTokens, satisfied},
		{"entire block unknown", ec2DisabledValue, ec2MaskedBlock, indeterminate},
		{"masked list element", ec2RequiredValue, `{"metadata_options":[true]}`, indeterminate},
		{"masked endpoint invalidates disabled", ec2DisabledValue, ec2MaskedEndpoint, indeterminate},
		{"masked endpoint invalidates required", ec2RequiredValue, ec2MaskedEndpoint, indeterminate},
		{"masked required", ec2RequiredValue, ec2MaskedTokens, indeterminate},
		{"masked optional", ec2OptionalValue, ec2MaskedTokens, indeterminate},
		{"empty mismatched list mask", ec2RequiredValue, `{"metadata_options":[]}`, indeterminate},
		{"non-object mask element", ec2RequiredValue, `{"metadata_options":[false]}`, indeterminate},
		{"multiple mask elements", ec2RequiredValue, `{"metadata_options":[{},{}]}`, indeterminate},
		{"unindexed object mask", ec2RequiredValue, `{"metadata_options":{"http_tokens":true}}`, indeterminate},
		{"invalid scalar mask", ec2DisabledValue, `{"metadata_options":[{"http_tokens":"unknown"}]}`, indeterminate},
		{"irrelevant nested unknown", ec2RequiredValue, `{"metadata_options":[{"http_protocol_ipv6":true}]}`, satisfied},
		{"block absent", `{"http_endpoint":"disabled","http_tokens":"required"}`, ec2EmptyMask, indeterminate},
		{"empty block list", `{"metadata_options":[]}`, ec2EmptyMask, indeterminate},
		{"null block", `{"metadata_options":null}`, ec2EmptyMask, indeterminate},
		{"object not list", `{"metadata_options":{"http_endpoint":"disabled"}}`, ec2EmptyMask, indeterminate},
		{"multiple blocks", `{"metadata_options":[{"http_endpoint":"disabled"},{"http_endpoint":"enabled"}]}`, ec2EmptyMask, indeterminate},
		{"nullable unknown list slot", `{"metadata_options":[null]}`, `{"metadata_options":[true]}`, indeterminate},
		{"known tokens missing endpoint", `{"metadata_options":[{"http_tokens":"required"}]}`, ec2EmptyMask, indeterminate},
		{"endpoint unknown enum", `{"metadata_options":[{"http_endpoint":"auto","http_tokens":"required"}]}`, ec2EmptyMask, indeterminate},
		{"tokens null", `{"metadata_options":[{"http_endpoint":"enabled","http_tokens":null}]}`, ec2EmptyMask, indeterminate},
		{"tokens mistyped", `{"metadata_options":[{"http_endpoint":"enabled","http_tokens":true}]}`, ec2EmptyMask, indeterminate},
		{"tokens unsupported enum", `{"metadata_options":[{"http_endpoint":"enabled","http_tokens":"future"}]}`, ec2EmptyMask, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := ec2PlanPrefix + ec2ResourcePrefix + tc.values + ec2UnknownPrefix + tc.mask + ec2ResourceSuffix + ec2PlanSuffix
			assertEC2Plan(t, raw, tc.want)
		})
	}
}

func TestEC2MetadataPlanScope(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement string
		want                   status
	}{
		{"update", `["create"]`, `["update"]`, satisfied},
		{"no-op", `["create"]`, `["no-op"]`, satisfied},
		{"delete only", `["create"]`, `["delete"]`, indeterminate},
		{"replacement", `["create"]`, `["delete","create"]`, indeterminate},
		{"different provider", awsProvider, "registry.terraform.io/example/aws", indeterminate},
		{"launch template not instance", `"type":"aws_instance"`, `"type":"aws_launch_template"`, indeterminate},
		{"different index", ec2Address, "module.compute.aws_instance.worker[1]", indeterminate},
		{"data source", `"managed"`, `"data"`, indeterminate},
		{"before only", `"after":`, `"before":`, indeterminate},
		{"duplicate match", ec2Resource, ec2Resource + "," + ec2Resource, indeterminate},
		{"incomplete plan", `"complete":true`, `"complete":false`, indeterminate},
		{"deferred plan", `"complete":true`, `"complete":true,"deferred_changes":[{}]`, indeterminate},
		{"deposed instance", `"mode":"managed"`, `"mode":"managed","deposed":"old"`, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertEC2Plan(t, strings.Replace(ec2Plan, tc.old, tc.replacement, 1), tc.want)
		})
	}
	neighbor := strings.Replace(ec2Resource, ec2Address, "module.compute.aws_instance.worker[1]", 1)
	selected := strings.Replace(ec2Resource, ec2RequiredValue, ec2OptionalValue, 1)
	assertEC2Plan(t, ec2PlanPrefix+neighbor+","+selected+ec2PlanSuffix, violation)
}

func assertEC2Plan(t *testing.T, raw string, want status) {
	t.Helper()
	var out bytes.Buffer
	err := WriteEC2Metadata(t.Context(), ec2Address, strings.NewReader(raw), &out)
	if err != nil || out.String() != ec2ReportPrefix+string(want)+ec2ReportSuffix {
		t.Fatalf("wanted %s, got %q (%v)", want, out.String(), err)
	}
}

func TestEC2MetadataPlanRejectsInvalidJSON(t *testing.T) {
	for _, raw := range []string{
		"[]", ec2Plan + "{}",
		strings.Replace(ec2Plan, `"http_endpoint":"enabled"`, `"http_endpoint":"enabled","http_endpoint":"disabled"`, 1),
	} {
		var out bytes.Buffer
		if err := WriteEC2Metadata(t.Context(), ec2Address, strings.NewReader(raw), &out); err == nil || out.Len() != 0 {
			t.Fatalf("malformed plan produced a report: %v", err)
		}
	}
}

func FuzzEC2MetadataPlan(f *testing.F) {
	f.Add([]byte(ec2Plan))
	f.Add([]byte(strings.Replace(ec2Plan, ec2KnownMask, ec2MaskedTokens, 1)))
	f.Add([]byte(ec2PlanPrefix + ec2PlanSuffix))
	f.Fuzz(func(t *testing.T, data []byte) {
		var out bytes.Buffer
		if err := WriteEC2Metadata(t.Context(), ec2Address, bytes.NewReader(data), &out); err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid plan produced a report")
			}
			return
		}
		var got result
		if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
			got.Version != reportVersion || got.Control != ec2MetadataControl {
			t.Fatalf("unexpected report: %v", err)
		}
		switch got.Status {
		case satisfied, violation, indeterminate:
		default:
			t.Fatalf("unexpected result %s", got.Status)
		}
	})
}
