// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gcsconfig

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/url"

	"github.com/ilstarno/tribunal/internal/publicaccess"
)

const (
	bucketURLScheme  = "https"
	bucketURLHost    = "storage.googleapis.com"
	bucketPathPrefix = "/storage/v1/b/"
)

type bucketTransport struct {
	next      http.RoundTripper
	bucket    string
	project   string
	token     string
	attempted bool
	valid     bool
	status    publicaccess.Status
}

func (b *bucketTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if b.attempted || request == nil || !b.matches(request) {
		return nil, errUnavailable
	}
	b.attempted = true
	scoped := request.Clone(request.Context())
	scoped.Header = make(http.Header)
	scoped.Header.Set("Authorization", "Bearer "+b.token)
	response, err := b.next.RoundTrip(scoped)
	if err != nil || response == nil || response.Body == nil {
		return nil, errUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil || len(body) > maxResponseBytes {
		return nil, errUnavailable
	}
	b.status, b.valid = classifyBucket(body, b.bucket, b.project)
	if !b.valid {
		return nil, errUnavailable
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	return response, nil
}

func (b *bucketTransport) matches(request *http.Request) bool {
	u := request.URL
	if u == nil || request.RequestURI != "" || u.ForceQuery || request.Method != http.MethodGet || u.Scheme != bucketURLScheme || u.Host != bucketURLHost ||
		(request.Host != "" && request.Host != bucketURLHost) || u.User != nil || u.Opaque != "" || u.Fragment != "" ||
		u.EscapedPath() != bucketPathPrefix+b.bucket || request.Body != nil {
		return false
	}
	want := url.Values{
		"alt": {"json"}, "fields": {bucketFields},
		"prettyPrint": {"false"}, "projection": {bucketProjection},
	}
	return u.RawQuery == want.Encode()
}

func classifyBucket(body []byte, bucket, project string) (publicaccess.Status, bool) {
	var fields map[string]jsontext.Value
	if json.Unmarshal(body, &fields) != nil || !matchedString(fields["name"], bucket) ||
		!matchedString(fields["projectNumber"], project) {
		return publicaccess.Indeterminate, false
	}
	var iam map[string]jsontext.Value
	if json.Unmarshal(fields["iamConfiguration"], &iam) == nil &&
		matchedString(iam["publicAccessPrevention"], "enforced") {
		return publicaccess.Satisfied, true
	}
	return publicaccess.Indeterminate, true
}

func matchedString(raw jsontext.Value, expected string) bool {
	var actual string
	return json.Unmarshal(raw, &actual) == nil && actual == expected
}
