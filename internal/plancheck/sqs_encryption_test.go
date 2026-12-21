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
	sqsAddress         = "module.jobs.aws_sqs_queue.events[0]"
	sqsPlanPrefix      = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[`
	sqsResourcePrefix  = `{"address":"` + sqsAddress + `","mode":"managed","type":"` + sqsQueueType + `","provider_name":"` + awsProvider + `","change":{"actions":["create"],"after":`
	sqsUnknownPrefix   = `,"after_unknown":`
	sqsResourceSuffix  = `}}`
	sqsPlanSuffix      = `]}`
	sqsEnabled         = `{"sqs_managed_sse_enabled":true}`
	sqsDisabled        = `{"sqs_managed_sse_enabled":false,"kms_master_key_id":null}`
	sqsEnabledWithKey  = `{"sqs_managed_sse_enabled":true,"kms_master_key_id":"alias/synthetic"}`
	sqsDisabledWithKey = `{"sqs_managed_sse_enabled":false,"kms_master_key_id":"alias/synthetic"}`
	sqsUnmasked        = `{}`
	sqsUnknownFlag     = `{"sqs_managed_sse_enabled":true}`
	sqsUnknownKey      = `{"kms_master_key_id":true}`
	sqsResource        = sqsResourcePrefix + sqsEnabled + sqsUnknownPrefix + sqsUnmasked + sqsResourceSuffix
	sqsPlan            = sqsPlanPrefix + sqsResource + sqsPlanSuffix
	sqsReportPrefix    = `{"version":1,"control":"` + sqsEncryptionControl + `","status":"`
	sqsReportSuffix    = `"}`
)

func TestSQSEncryptionPlan(t *testing.T) {
	for _, tc := range []struct {
		name, values, mask string
		want               status
	}{
		{"known enabled no key", sqsEnabled, sqsUnmasked, satisfied},
		{"known disabled null key", sqsDisabled, sqsUnmasked, violation},
		{"empty key", `{"sqs_managed_sse_enabled":true,"kms_master_key_id":""}`, sqsUnmasked, satisfied},
		{"known null flag", `{"sqs_managed_sse_enabled":null}`, sqsUnmasked, indeterminate},
		{"flag not boolean", `{"sqs_managed_sse_enabled":"true"}`, sqsUnmasked, indeterminate},
		{"omitted both settings", sqsUnmasked, sqsUnmasked, indeterminate},
		{"alternate mode", sqsDisabledWithKey, sqsUnmasked, indeterminate},
		{"contradictory settings", sqsEnabledWithKey, sqsUnmasked, indeterminate},
		{"key not string", `{"sqs_managed_sse_enabled":true,"kms_master_key_id":123}`, sqsUnmasked, indeterminate},
		{"masked flag beats literal true", sqsEnabled, sqsUnknownFlag, indeterminate},
		{"masked flag beats literal false", sqsDisabled, sqsUnknownFlag, indeterminate},
		{"masked key beats absent", sqsEnabled, sqsUnknownKey, indeterminate},
		{"masked key beats null", sqsDisabled, sqsUnknownKey, indeterminate},
		{"unsupported mask scalar", sqsEnabled, "true", indeterminate},
		{"unrelated unknown stays irrelevant", sqsEnabled, `{"arn":true}`, satisfied},
		{"unrelated kms setting is not a key", `{"sqs_managed_sse_enabled":false,"kms_data_key_reuse_period_seconds":300}`, sqsUnmasked, violation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := sqsPlanPrefix + sqsResourcePrefix + tc.values + sqsUnknownPrefix + tc.mask + sqsResourceSuffix + sqsPlanSuffix
			assertSQSPlan(t, input, tc.want)
		})
	}
}

func TestSQSEncryptionPlanScope(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement string
		want                   status
	}{
		{"update", `["create"]`, `["update"]`, satisfied},
		{"no-op", `["create"]`, `["no-op"]`, satisfied},
		{"delete only", `["create"]`, `["delete"]`, indeterminate},
		{"replacement", `["create"]`, `["delete","create"]`, indeterminate},
		{"different provider", awsProvider, "registry.terraform.io/example/aws", indeterminate},
		{"different resource", `"type":"aws_sqs_queue"`, `"type":"aws_sqs_queue_policy"`, indeterminate},
		{"different index", sqsAddress, "module.jobs.aws_sqs_queue.events[1]", indeterminate},
		{"data source", `"managed"`, `"data"`, indeterminate},
		{"before only", `"after":`, `"before":`, indeterminate},
		{"duplicate match", sqsResource, sqsResource + "," + sqsResource, indeterminate},
		{"incomplete plan", `"complete":true`, `"complete":false`, indeterminate},
		{"plan errored", `"errored":false`, `"errored":true`, indeterminate},
		{"deferred plan", `"complete":true`, `"complete":true,"deferred_changes":[{}]`, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSQSPlan(t, strings.Replace(sqsPlan, tc.old, tc.replacement, 1), tc.want)
		})
	}
}

func assertSQSPlan(t *testing.T, raw string, want status) {
	t.Helper()
	var out bytes.Buffer
	err := WriteSQSEncryption(t.Context(), sqsAddress, strings.NewReader(raw), &out)
	if err != nil || out.String() != sqsReportPrefix+string(want)+sqsReportSuffix {
		t.Fatalf("wanted %s, got %q (%v)", want, out.String(), err)
	}
}

func TestSQSEncryptionPlanRejectsMalformed(t *testing.T) {
	for _, raw := range []string{
		"[]", sqsPlan + "{}",
		strings.Replace(sqsPlan, sqsEnabled, `{"sqs_managed_sse_enabled":true,"sqs_managed_sse_enabled":false}`, 1),
	} {
		var out bytes.Buffer
		if err := WriteSQSEncryption(t.Context(), sqsAddress, strings.NewReader(raw), &out); err == nil || out.Len() != 0 {
			t.Fatalf("invalid plan produced a report: %v", err)
		}
	}
}

func FuzzSQSEncryptionPlan(f *testing.F) {
	f.Add([]byte(sqsPlan))
	f.Add([]byte(strings.Replace(sqsPlan, sqsEnabled, sqsDisabledWithKey, 1)))
	f.Add([]byte(sqsPlanPrefix + sqsPlanSuffix))
	f.Fuzz(func(t *testing.T, data []byte) {
		var out bytes.Buffer
		if err := WriteSQSEncryption(t.Context(), sqsAddress, bytes.NewReader(data), &out); err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid plan produced a report")
			}
			return
		}
		var got result
		if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
			got.Version != reportVersion || got.Control != sqsEncryptionControl {
			t.Fatalf("unexpected report: %v", err)
		}
		switch got.Status {
		case satisfied, violation, indeterminate:
		default:
			t.Fatalf("unexpected result %s", got.Status)
		}
	})
}
