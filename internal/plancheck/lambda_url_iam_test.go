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
	lambdaAddress   = "module.jobs.aws_lambda_function_url.reconcile[0]"
	lambdaModeField = `"authorization_type":"AWS_IAM"`
	lambdaMask      = `"after_unknown":{"function_url":true}`
	lambdaResource  = `{"address":"` + lambdaAddress + `","provider_name":"` + awsProvider + `","mode":"managed","type":"` + lambdaURLType + `","change":{"actions":["update"],"after":{` + lambdaModeField + `,"function_name":"synthetic-private-name"},` + lambdaMask + `}}`
	lambdaPlan      = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[` + lambdaResource + `]}`
)

func TestLambdaURLIAM(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement string
		want                   status
	}{
		{"IAM mode", lambdaModeField, lambdaModeField, satisfied},
		{"none", lambdaModeField, `"authorization_type":"NONE"`, violation},
		{"case sensitive", lambdaModeField, `"authorization_type":"aws_iam"`, indeterminate},
		{"future enum", lambdaModeField, `"authorization_type":"FUTURE"`, indeterminate},
		{"missing", lambdaModeField + ",", "", indeterminate},
		{"null", lambdaModeField, `"authorization_type":null`, indeterminate},
		{"wrong type", lambdaModeField, `"authorization_type":true`, indeterminate},
		{"masked", lambdaMask, `"after_unknown":{"authorization_type":true}`, indeterminate},
		{"malformed marker", lambdaMask, `"after_unknown":{"authorization_type":[]}`, indeterminate},
		{"unrelated neighbor", lambdaAddress, "aws_lambda_function_url.neighbor", indeterminate},
		{"another provider", awsProvider, "registry.terraform.io/example/aws", indeterminate},
		{"function instead of URL", `"type":"` + lambdaURLType + `"`, `"type":"aws_lambda_function"`, indeterminate},
		{"permission instead of URL", `"type":"` + lambdaURLType + `"`, `"type":"aws_lambda_permission"`, indeterminate},
		{"data not managed", `"mode":"managed"`, `"mode":"data"`, indeterminate},
		{"before not after", `"after"`, `"before"`, indeterminate},
		{"not planned", `["update"]`, `["delete"]`, indeterminate},
		{"duplicate", lambdaResource, lambdaResource + "," + lambdaResource, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(lambdaPlan, tc.old, tc.replacement, 1)
			var out bytes.Buffer
			err := WriteLambdaURLIAM(t.Context(), lambdaAddress, strings.NewReader(raw), &out)
			var got result
			if err != nil || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
				got != (result{Version: reportVersion, Control: lambdaURLIAMControl, Status: tc.want}) {
				t.Fatalf("want %s, got %q (%v)", tc.want, out.String(), err)
			}
		})
	}
}

func TestLambdaURLIAMRejectsMalformed(t *testing.T) {
	for _, raw := range []string{
		lambdaPlan + "{}",
		strings.Replace(lambdaPlan, lambdaModeField, lambdaModeField+`,"authorization_type":"NONE"`, 1),
	} {
		var out bytes.Buffer
		if err := WriteLambdaURLIAM(t.Context(), lambdaAddress, strings.NewReader(raw), &out); err == nil || out.Len() != 0 {
			t.Fatalf("malformed plan produced output %q (error %v)", out.String(), err)
		}
	}
}

func FuzzLambdaURLIAM(f *testing.F) {
	f.Add(lambdaPlan)
	f.Add(strings.Replace(lambdaPlan, lambdaModeField, `"authorization_type":"NONE"`, 1))
	f.Add(strings.Replace(lambdaPlan, lambdaMask, `"after_unknown":{"authorization_type":true}`, 1))
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := WriteLambdaURLIAM(t.Context(), lambdaAddress, strings.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("rejected plan produced output")
			}
			return
		}
		var got result
		if json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
			got.Version != reportVersion || got.Control != lambdaURLIAMControl {
			t.Fatalf("unexpected report %q", out.String())
		}
		switch got.Status {
		case satisfied, violation, indeterminate:
		default:
			t.Fatalf("unexpected status %q", got.Status)
		}
	})
}
