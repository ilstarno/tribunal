// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	testSubscription      = "00000000-0000-4000-8000-000000000123"
	testGroup             = "Fixture_(west)"
	testAccount           = "examplestorage"
	testToken             = "provider-fixture-secret"
	testProperty          = `"publicNetworkAccess":`
	testRegistrationError = `{"error":{"code":"MissingSubscriptionRegistration","message":"provider-fixture-secret"}}`
	testResource          = `{"id":"/subscriptions/` + testSubscription + `/resourceGroups/` + testGroup + `/providers/Microsoft.Storage/storageAccounts/` + testAccount + `","properties":`
)

type fakeRoundTripper func(*http.Request) (*http.Response, error)

func (trip fakeRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return trip(req) }

func testTarget(t *testing.T) storageTarget {
	t.Helper()
	target, ok := parseStorageTarget(testSubscription, testGroup, testAccount)
	if !ok {
		t.Fatal("invalid storage fixture")
	}
	return target
}

func testStorageCredential(t *testing.T) storageCredential {
	t.Helper()
	now := time.Now()
	expires := strconv.FormatInt(now.Add(time.Minute).Unix(), unixBase)
	cred, err := readStorageCredential(testToken, expires, now)
	if err != nil {
		t.Fatal(err)
	}
	return cred
}

func TestStorageAccountThroughSDK(t *testing.T) {
	target := testTarget(t)
	cred := testStorageCredential(t)
	for _, tc := range []struct {
		name, raw string
		want      verdict
	}{
		{"enabled", testResource + "{" + testProperty + `"Enabled"}}`, violates},
		{"disabled", testResource + "{" + testProperty + `"Disabled"}}`, satisfied},
		{"perimeter", testResource + "{" + testProperty + `"SecuredByPerimeter"}}`, indeterminate},
		{"future", testResource + "{" + testProperty + `"Other"}}`, indeterminate},
		{"absent", testResource + `{}}`, indeterminate},
		{"null", testResource + "{" + testProperty + `null}}`, indeterminate},
		{"null properties", testResource + `null}`, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			base := fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodGet || r.URL.Host != armHost || r.URL.Scheme != httpsScheme ||
					r.URL.Path != target.path() || r.URL.EscapedPath() != target.escapedPath() ||
					r.URL.RawQuery != storageVersionQuery || r.Header.Get("Authorization") != "Bearer "+testToken {
					t.Error("unexpected Azure request")
				}
				if _, ok := r.Context().Deadline(); !ok {
					t.Error("request has no deadline")
				}
				return fixtureResponse(http.StatusOK, tc.raw), nil
			})
			var out bytes.Buffer
			err := writeStorageAccount(t.Context(), target, cred, base, &out)
			var report storageReport
			if err != nil || calls != 1 || json.Unmarshal(out.Bytes(), &report) != nil ||
				report.Status != tc.want || report.Source != storageEvidence || report.Control != storageControl {
				t.Fatalf("unexpected result: %v, %q, calls=%d", err, &out, calls)
			}
			for _, private := range []string{testSubscription, testGroup, testAccount, testToken} {
				if strings.Contains(out.String(), private) {
					t.Fatal("identity or credentials leaked")
				}
			}
		})
	}
}

func fixtureResponse(code int, raw string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(raw)), Header: make(http.Header)}
}

func TestStorageAccountInvalidResponseProducesNoReport(t *testing.T) {
	target := testTarget(t)
	cred := testStorageCredential(t)
	for _, tc := range []struct {
		name string
		code int
		raw  string
	}{
		{"registration required", http.StatusConflict, testRegistrationError},
		{"redirect", http.StatusMovedPermanently, testToken},
		{"denied", http.StatusForbidden, testToken},
		{"missing", http.StatusNotFound, testToken},
		{"throttled", http.StatusTooManyRequests, testToken},
		{"authentication", http.StatusUnauthorized, testToken},
		{"duplicate field", http.StatusOK, testResource + "{" + testProperty + `"Enabled",` + testProperty + `"Disabled"}}`},
		{"trailing JSON", http.StatusOK, testResource + `{}}{}`},
		{"malformed", http.StatusOK, testResource},
		{"wrong identity", http.StatusOK, strings.ReplaceAll(testResource+`{}}`, testAccount, "otherstorage")},
		{"wrong type", http.StatusOK, testResource + "{" + testProperty + `true}}`},
		{"oversize", http.StatusOK, strings.Repeat(" ", maxBodyBytes) + testResource + `{}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			base := fakeRoundTripper(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodGet {
					t.Error("unexpected write")
				}
				resp := fixtureResponse(tc.code, tc.raw)
				resp.Header.Set("Location", "https://example.invalid")
				if tc.code == http.StatusUnauthorized {
					resp.Header.Set("WWW-Authenticate", `Bearer authorization_uri="https://example.invalid", claims="fixture-claims"`)
				}
				return resp, nil
			})
			var out bytes.Buffer
			err := writeStorageAccount(t.Context(), target, cred, base, &out)
			if !errors.Is(err, errUnavailable) || calls != 1 || out.Len() != 0 || strings.Contains(err.Error(), testToken) {
				t.Fatalf("unexpected result: %v, %q, calls=%d", err, &out, calls)
			}
		})
	}
}
