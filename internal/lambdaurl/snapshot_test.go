// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lambdaurl

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

const (
	syntheticARN   = "arn:aws:lambda:us-east-1:123456789012:function:reconcile:production"
	evidencePrefix = `{"FunctionArn":"` + syntheticARN + `"`
	fullResponse   = evidencePrefix + `,"AuthType":"AWS_IAM","FunctionUrl":"https://endpoint.example.invalid","InvokeMode":"BUFFERED","Cors":{"AllowOrigins":["https://app.example.invalid"]},"CreationTime":"2000-01-01T00:00:00Z","LastModifiedTime":"2000-01-01T00:00:00Z"}`
)

func TestSnapshot(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want Status
	}{
		{fullResponse, Satisfied},
		{strings.Replace(fullResponse, "AWS_IAM", "NONE", 1), Violation},
		{strings.Replace(fullResponse, "AWS_IAM", "new-mode", 1), Indeterminate},
		{evidencePrefix + `}`, Indeterminate},
		{evidencePrefix + `,"AuthType":null}`, Indeterminate},
	} {
		var out bytes.Buffer
		err := CheckSnapshot(t.Context(), syntheticARN, strings.NewReader(tc.raw), &out)
		var got report
		if err != nil || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
			got != (report{version, savedResponse, Control, tc.want}) {
			t.Fatalf("want %s, got %q (%v)", tc.want, out.String(), err)
		}
	}
}

func TestSnapshotRejectsUnsafeOrUnscopedEvidence(t *testing.T) {
	for _, tc := range []struct {
		expected, raw string
		want          error
	}{
		{"reconcile", fullResponse, errSelection},
		{strings.TrimSuffix(syntheticARN, ":production"), fullResponse, errScope},
		{strings.Replace(syntheticARN, "production", "staging", 1), fullResponse, errScope},
		{strings.Replace(syntheticARN, "123456789012", "123456789013", 1), fullResponse, errScope},
		{syntheticARN, `{"AuthType":"AWS_IAM"}`, errScope},
		{syntheticARN, evidencePrefix + `,"AuthType":"NONE","AuthType":"AWS_IAM"}`, errSnapshot},
		{syntheticARN, evidencePrefix + `,"authType":"AWS_IAM"}`, errSnapshot},
		{syntheticARN, evidencePrefix + `,"AuthType":true}`, errSnapshot},
		{syntheticARN, `{"result":` + fullResponse + `}`, errSnapshot},
		{syntheticARN, fullResponse + `{}`, errSnapshot},
		{syntheticARN, strings.Repeat(" ", maxInputBytes+1), errSnapshot},
	} {
		var out bytes.Buffer
		err := CheckSnapshot(t.Context(), tc.expected, strings.NewReader(tc.raw), &out)
		if !errors.Is(err, tc.want) || out.Len() != 0 {
			t.Fatalf("want %v with no report, got %q (%v)", tc.want, out.String(), err)
		}
	}
}

func FuzzSnapshot(f *testing.F) {
	f.Add(fullResponse)
	f.Add(evidencePrefix + `,"AuthType":"NONE"}`)
	f.Add(evidencePrefix + `}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := CheckSnapshot(t.Context(), syntheticARN, strings.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid snapshot produced output")
			}
			return
		}
		var got report
		if json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
			got.Version != version || got.Evidence != savedResponse || got.Control != Control {
			t.Fatalf("unexpected report %q", out.String())
		}
		switch got.Status {
		case Satisfied, Violation, Indeterminate:
		default:
			t.Fatalf("unexpected status %q", got.Status)
		}
	})
}
