// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gcsconfig

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestBucketSDKContract(t *testing.T) {
	const bucket = "fixture-bucket"
	const project = "123456789"
	const token = "fixture-token"
	const config = `{"name":"fixture-bucket","projectNumber":"123456789"`
	const wantURL = "https://storage.googleapis.com/storage/v1/b/fixture-bucket?alt=json&fields=name%2CprojectNumber%2CiamConfiguration%28publicAccessPrevention%29&prettyPrint=false&projection=noAcl"
	tests := []struct {
		name, body, want string
		code             int
	}{
		{"enforced", config + `,"iamConfiguration":{"publicAccessPrevention":"enforced"}}`, "satisfied", http.StatusOK},
		{"inherited", config + `,"iamConfiguration":{"publicAccessPrevention":"inherited"}}`, "indeterminate", http.StatusOK},
		{"malformed iam structure", config + `,"iamConfiguration":[]}`, "", http.StatusOK},
		{"null", config + `,"iamConfiguration":null}`, "indeterminate", http.StatusOK},
		{"missing", config + `}`, "indeterminate", http.StatusOK},
		{"future", config + `,"iamConfiguration":{"publicAccessPrevention":"future"}}`, "indeterminate", http.StatusOK},
		{"duplicate nested field", config + `,"iamConfiguration":{"publicAccessPrevention":"inherited","publicAccessPrevention":"enforced"}}`, "", http.StatusOK},
		{"duplicate identity", config + `,"projectNumber":"123456789"}`, "", http.StatusOK},
		{"wrong project", strings.Replace(config, project, "987654321", 1) + `}`, "", http.StatusOK},
		{"wrong bucket", strings.Replace(config, bucket, "other-bucket", 1) + `}`, "", http.StatusOK},
		{"numeric project", strings.Replace(config, fmt.Sprintf("%q", project), project, 1) + `}`, "", http.StatusOK},
		{"trailing root", config + `}{}`, "", http.StatusOK},
		{"oversized", config + `}` + strings.Repeat(" ", maxResponseBytes), "", http.StatusOK},
		{"redirect", "", "", http.StatusFound},
		{"too many requests", "", "", http.StatusTooManyRequests},
		{"denial", token, "", http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			var requests int
			next := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				requests++
				if r.Method != http.MethodGet || r.URL.String() != wantURL || r.Header.Get("Authorization") != "Bearer "+token {
					t.Fatalf("wrong SDK request: %s %s", r.Method, r.URL)
				}
				return &http.Response{StatusCode: test.code, Header: http.Header{"Location": {"https://example.invalid/"}}, Body: io.NopCloser(strings.NewReader(test.body))}, nil
			})
			err := writeBucket(context.Background(), bucket, project, token, "", next, &out)
			if requests != 1 {
				t.Fatalf("got %d requests", requests)
			}
			if test.want == "" {
				if err != errUnavailable || out.Len() != 0 {
					t.Fatalf("got %v and %q", err, &out)
				}
			} else if err != nil || !strings.Contains(out.String(), fmt.Sprintf(`"status":%q`, test.want)) ||
				strings.Contains(out.String(), fmt.Sprintf("%q", bucket)) ||
				strings.Contains(out.String(), token) || strings.Contains(out.String(), project) {
				t.Fatalf("got %v and %q", err, &out)
			}
		})
	}
}

func TestBucketRefusesAmbientClientCertificate(t *testing.T) {
	var out bytes.Buffer
	next := roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, errUnavailable
	})
	err := writeBucket(context.Background(), "fixture-bucket", "123456789", "fixture-token", "TrUe", next, &out)
	if err != errCredentials || out.Len() != 0 {
		t.Fatalf("got %v and %q", err, &out)
	}
}

func TestBucketTransportDropsInheritedHeaders(t *testing.T) {
	const endpoint = "https://storage.googleapis.com/storage/v1/b/fixture-bucket?alt=json&fields=name%2CprojectNumber%2CiamConfiguration%28publicAccessPrevention%29&prettyPrint=false&projection=noAcl"
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Cookie", "fixture-session")
	request.Header.Set("X-Goog-User-Project", "other-project")
	request.Header.Set("X-Private-Context", "fixture-private")
	transport := bucketTransport{bucket: "fixture-bucket", project: "123456789", token: "fixture-token", next: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if len(r.Header) != 1 || r.Header.Get("Authorization") != "Bearer fixture-token" {
			t.Fatal("transport forwarded inherited headers")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"name":"fixture-bucket","projectNumber":"123456789"}`))}, nil
	})}
	response, err := transport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if _, err := transport.RoundTrip(request); err != errUnavailable {
		t.Fatal("transport permitted a second request")
	}
}

func FuzzBucketIdentityResponse(f *testing.F) {
	const bucket = "fixture-bucket"
	const project = "123456789"
	const identity = `{"name":"fixture-bucket","projectNumber":"123456789"`
	f.Add(identity + `}`)
	f.Add(identity + `,"iamConfiguration":{"publicAccessPrevention":"enforced"}}`)
	f.Add(identity + `,"projectNumber":"123456789"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > maxResponseBytes {
			return
		}
		_, valid := classifyBucket([]byte(raw), bucket, project)
		if !valid {
			return
		}
		if _, valid := classifyBucket([]byte(raw+`{}`), bucket, project); valid {
			t.Fatal("accepted a trailing JSON value")
		}
		if _, valid := classifyBucket([]byte(raw), bucket, project+"0"); valid {
			t.Fatal("accepted the wrong project")
		}
	})
}
