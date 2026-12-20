// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/ilstarno/tribunal/internal/publicaccess"
)

const (
	s3FixtureRegion = "us-west-2"
	s3FixtureBucket = "fixture.bucket"
	s3FixtureOwner  = "123456789012"
	s3FixtureHost   = "s3.us-west-2.amazonaws.com"
	s3FixturePath   = "/fixture.bucket"
	s3FixtureAccess = "fixture_access_key"
	s3FixtureSecret = "fixture_secret_key"
	s3FixtureToken  = "fixture_session_token"
	s3FixtureRoot   = "<PublicAccessBlockConfiguration>"
	s3FixtureClose  = "</PublicAccessBlockConfiguration>"
	s3FixtureIgnore = "<IgnorePublicAcls>TRUE</IgnorePublicAcls>"
	s3FixtureXML    = `<?xml version="1.0" encoding="UTF-8"?><PublicAccessBlockConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><BlockPublicAcls>true</BlockPublicAcls>` +
		s3FixtureIgnore + "<BlockPublicPolicy>true</BlockPublicPolicy><RestrictPublicBuckets>true</RestrictPublicBuckets>" + s3FixtureClose
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func fixtureCredentials() aws.CredentialsProvider {
	return aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: s3FixtureAccess, SecretAccessKey: s3FixtureSecret, SessionToken: s3FixtureToken}, nil
	})
}

func fixtureResponse(status int, raw string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(raw)), Header: make(http.Header)}
}

func TestS3BucketThroughSDK(t *testing.T) {
	partial := strings.Replace(s3FixtureXML, s3FixtureIgnore, "", 1)
	disabled := strings.Replace(partial, "<BlockPublicPolicy>true", "<BlockPublicPolicy>false", 1)
	cases := []struct {
		name, input string
		want        publicaccess.Status
	}{
		{name: "four flags enabled", input: s3FixtureXML, want: publicaccess.Satisfied},
		{name: "one flag omitted", input: partial, want: publicaccess.Indeterminate},
		{name: "one disabled with another omitted", input: disabled, want: publicaccess.Violation},
		{name: "empty settings", input: s3FixtureRoot + s3FixtureClose, want: publicaccess.Indeterminate},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			calls := 0
			r := fixtureTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != http.MethodGet || req.URL.Scheme != commercialScheme || req.URL.Host != s3FixtureHost ||
					req.URL.EscapedPath() != s3FixturePath || !req.URL.Query().Has(accessBlockQuery) ||
					len(req.URL.Query()) != 1 || req.Header.Get(expectedOwner) != s3FixtureOwner ||
					!strings.Contains(req.Header.Get("Authorization"), s3FixtureAccess) ||
					req.Header.Get("X-Amz-Security-Token") != s3FixtureToken {
					t.Error("SDK request did not match the fixed read-only scope")
				}
				if _, ok := req.Context().Deadline(); !ok {
					t.Error("SDK request had no deadline")
				}
				return fixtureResponse(http.StatusOK, tc.input), nil
			})
			err := writeS3Bucket(t.Context(), s3FixtureRegion, s3FixtureBucket, s3FixtureOwner, fixtureCredentials(), r, &output)
			var report s3Report
			if err != nil || calls != 1 || json.Unmarshal(output.Bytes(), &report) != nil ||
				report.Status != tc.want || report.Source != s3Evidence || report.Control != s3Control {
				t.Fatalf("unexpected result: %v, %q, calls=%d", err, &output, calls)
			}
			for _, private := range []string{s3FixtureBucket, s3FixtureOwner, s3FixtureAccess, s3FixtureSecret, s3FixtureToken} {
				if strings.Contains(output.String(), private) {
					t.Fatal("source or credential leaked in output")
				}
			}
		})
	}
}

func TestS3BucketUnknownEvidenceProducesNoReport(t *testing.T) {
	cases := []struct {
		name string
		code int
		body string
	}{
		{name: "wrong region", code: http.StatusMovedPermanently, body: s3FixtureSecret},
		{name: "access denied", code: http.StatusForbidden, body: s3FixtureSecret},
		{name: "not found", code: http.StatusNotFound, body: s3FixtureSecret},
		{name: "partial HTTP", code: http.StatusPartialContent, body: s3FixtureXML},
		{name: "malformed XML", code: http.StatusOK, body: s3FixtureRoot},
		{name: "wrong root", code: http.StatusOK, body: "<other/>"},
		{name: "duplicate field", code: http.StatusOK, body: s3FixtureRoot + s3FixtureIgnore + s3FixtureIgnore + s3FixtureClose},
		{name: "second root", code: http.StatusOK, body: s3FixtureXML + "<other/>"},
		{name: "oversized", code: http.StatusOK, body: strings.Repeat(" ", maxBodyBytes) + s3FixtureXML},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			calls := 0
			r := fixtureTransport(func(*http.Request) (*http.Response, error) {
				calls++
				return fixtureResponse(tc.code, tc.body), nil
			})
			err := writeS3Bucket(t.Context(), s3FixtureRegion, s3FixtureBucket, s3FixtureOwner, fixtureCredentials(), r, &output)
			if !errors.Is(err, errS3Unavailable) || output.Len() != 0 || calls != 1 ||
				strings.Contains(err.Error(), s3FixtureSecret) {
				t.Fatalf("unexpected outcome: %v, %q, calls=%d", err, &output, calls)
			}
		})
	}
}

func TestS3TargetAndCredentialsFailBeforeNetwork(t *testing.T) {
	r := fixtureTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, nil
	})
	for _, bucket := range []string{"other/path", "bucket?x", "10.0.0.1", "bucket..other", "bucket--x-s3", "bucket-s3alias"} {
		if err := writeS3Bucket(t.Context(), s3FixtureRegion, bucket, s3FixtureOwner, fixtureCredentials(), r, io.Discard); !errors.Is(err, errAWSTarget) {
			t.Fatalf("accepted unsupported bucket %q: %v", bucket, err)
		}
	}
	t.Setenv("AWS_ACCESS_KEY_ID", s3FixtureAccess)
	t.Setenv("AWS_SECRET_ACCESS_KEY", s3FixtureSecret)
	t.Setenv(accessKeyEnv, "")
	t.Setenv(secretKeyEnv, "")
	if err := writeS3Bucket(t.Context(), s3FixtureRegion, s3FixtureBucket, s3FixtureOwner, explicitCredentialProvider(), r, io.Discard); !errors.Is(err, errAWSCredentials) {
		t.Fatal(err)
	}
}
