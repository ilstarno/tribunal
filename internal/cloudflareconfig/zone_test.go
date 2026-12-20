// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cloudflareconfig

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

const (
	fixtureID         = "0123456789abcdef0123456789abcdef"
	fixtureToken      = "excluded-fixture-token"
	fixtureStrict     = `{"success":true,"errors":[],"result":{"id":"ssl","value":"strict","modified_on":null}}`
	fixtureOriginPull = `{"success":true,"result":{"id":"ssl","value":"origin_pull"}}`
	fixtureFull       = `{"success":true,"result":{"id":"ssl","value":"full"}}`
	fixtureFlexible   = `{"success":true,"result":{"id":"ssl","value":"flexible"}}`
	fixtureOff        = `{"success":true,"result":{"id":"ssl","value":"off"}}`
	fixtureFuture     = `{"success":true,"result":{"id":"ssl","value":"future"}}`
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCollectZoneSSL(t *testing.T) {
	t.Setenv("CLOUDFLARE_BASE_URL", "https://example.invalid/")
	t.Setenv("CLOUDFLARE_API_TOKEN", "not-the-tribunal-token")
	t.Setenv("CLOUDFLARE_CUSTOM_HEADERS", "x-ambient-header: unexpected")
	cases := []struct {
		name, body string
		want       verdict
	}{
		{"strict", fixtureStrict, satisfied}, {"origin pull", fixtureOriginPull, satisfied},
		{"full", fixtureFull, violation}, {"flexible", fixtureFlexible, violation},
		{"off", fixtureOff, violation}, {"future", fixtureFuture, indeterminate},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			calls := 0
			transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				want := zoneEndpoint + "zones/" + fixtureID + zonePathSuffix
				if r.URL.String() != want || r.Method != http.MethodGet || r.Body != nil ||
					len(r.Header) != 1 || r.Header.Get("Authorization") != bearerPrefix+fixtureToken {
					t.Fatal("SDK request did not match the allowed read scope")
				}
				deadline, ok := r.Context().Deadline()
				if !ok || time.Until(deadline) > requestBudget {
					t.Fatal("missing request deadline")
				}
				return fixtureResponse(r, http.StatusOK, test.body), nil
			})
			if err := writeZoneSSL(t.Context(), fixtureID, fixtureToken, transport, &out); err != nil {
				t.Fatal(err)
			}
			var got zoneReport
			if err := json.Unmarshal(out.Bytes(), &got); err != nil ||
				got != (zoneReport{reportVersion, zoneControl, zoneEvidence, test.want}) || calls != 1 {
				t.Fatal("incorrect verification report or call count")
			}
			if strings.Contains(out.String(), fixtureID) || strings.Contains(out.String(), fixtureToken) {
				t.Fatal("private value leaked")
			}
		})
	}
}

func TestRejectZoneEvidence(t *testing.T) {
	cases := []struct {
		name, body string
		code       int
	}{
		{"redirect", fixtureStrict, http.StatusFound}, {"denied", fixtureStrict, http.StatusForbidden},
		{"rate limit", fixtureStrict, http.StatusTooManyRequests}, {"partial", fixtureStrict, http.StatusPartialContent},
		{"false success", `{"success":false,"result":{"id":"ssl","value":"strict"}}`, http.StatusOK},
		{"omitted success", `{"result":{"id":"ssl","value":"strict"}}`, http.StatusOK},
		{"error entries", `{"success":true,"errors":[{"message":"server private note"}],"result":{"id":"ssl","value":"strict"}}`, http.StatusOK},
		{"wrong setting", `{"success":true,"result":{"id":"unknown","value":"strict"}}`, http.StatusOK},
		{"null value", `{"success":true,"result":{"id":"ssl","value":null}}`, http.StatusOK},
		{"numeric value", `{"success":true,"result":{"id":"ssl","value":1}}`, http.StatusOK},
		{"duplicate value", `{"success":true,"result":{"id":"ssl","value":"full","value":"strict"}}`, http.StatusOK},
		{"trailing JSON", fixtureStrict + `{}`, http.StatusOK},
		{"oversize", fixtureStrict + strings.Repeat(" ", maxResponseBytes), http.StatusOK},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			calls := 0
			fake := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return fixtureResponse(r, test.code, test.body), nil
			})
			if err := writeZoneSSL(t.Context(), fixtureID, fixtureToken, fake, &out); !errors.Is(err, errUnavailable) || out.Len() != 0 || calls != 1 {
				t.Fatal("invalid or incomplete evidence was accepted or retried")
			}
		})
	}
}

func TestValidateZoneBeforeNetwork(t *testing.T) {
	cases := []struct {
		zone, token string
		want        error
	}{
		{strings.ToUpper(fixtureID), fixtureToken, errTarget}, {"", fixtureToken, errTarget},
		{fixtureID, "", errCredentials}, {fixtureID, "invalid token", errCredentials},
	}
	for _, test := range cases {
		fake := roundTripFunc(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })
		if err := writeZoneSSL(t.Context(), test.zone, test.token, fake, io.Discard); !errors.Is(err, test.want) {
			t.Fatal("did not reject invalid input")
		}
	}
}

func fixtureResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}, "Location": {"https://example.invalid/"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}
}

func FuzzZoneSSLResponse(f *testing.F) {
	f.Add([]byte(fixtureStrict))
	f.Add([]byte(fixtureFull))
	f.Add([]byte(fixtureFuture))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > maxResponseBytes {
			return
		}
		got, valid := classifyZoneSSL(body)
		switch got {
		case satisfied, violation:
			if !valid {
				t.Fatal("definitive verdict from invalid evidence")
			}
		case indeterminate:
		default:
			t.Fatal("invalid verdict")
		}
		if valid {
			if _, accepted := classifyZoneSSL(append(bytes.Clone(body), []byte(`{}`)...)); accepted {
				t.Fatal("accepted trailing evidence")
			}
		}
	})
}
