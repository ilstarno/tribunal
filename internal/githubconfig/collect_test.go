// Project: Tribunal contributors
// Author: Indrit Zeqiri

package githubconfig

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const (
	fixtureRepository = "example/repository"
	fixtureBranch     = "release/v1"
	fixturePath       = "/repos/example/repository/rules/branches/release%2Fv1"
	fixtureToken      = "fixture_token"
	fixtureOrigin     = "private-organization-label"
	fixtureRule       = `{"type":"pull_request","ruleset_source_type":"Organization","ruleset_source":"private-organization-label","ruleset_id":17,"parameters":{"required_approving_review_count":1}}`
	fixtureEmpty      = "[]"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func fixtureResponse(code int, header http.Header, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: header, Body: io.NopCloser(strings.NewReader(body))}
}

func TestBranchRuleThroughSDK(t *testing.T) {
	cases := []struct {
		name, body string
		observed   bool
	}{
		{name: "inherited pull request rule", body: "[" + fixtureRule + "]", observed: true},
		{name: "no observed pull request rule", body: fixtureEmpty},
		{name: "different rule", body: `[{"type":"required_linear_history"}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			calls := 0
			transport := fixtureTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != http.MethodGet || req.URL.Scheme != apiScheme || req.URL.Host != apiHost ||
					req.URL.EscapedPath() != fixturePath || req.URL.RawQuery != pageQuery ||
					req.Header.Get(apiVersionHeader) != apiVersion ||
					req.Header.Get("Authorization") != "Bearer "+fixtureToken {
					t.Error("request escaped its expected scope")
				}
				if _, ok := req.Context().Deadline(); !ok {
					t.Error("request has no deadline")
				}
				return fixtureResponse(http.StatusOK, nil, tc.body), nil
			})
			err := writeBranchRule(t.Context(), fixtureRepository, fixtureBranch, fixtureToken, transport, &output)
			if err != nil || calls != 1 || strings.Contains(output.String(), fixtureOrigin) ||
				strings.Contains(output.String(), fixtureToken) {
				t.Fatalf("unexpected result: %v, %q, calls=%d", err, &output, calls)
			}
			want := `"pull_request_rule":false`
			if tc.observed {
				want = `"pull_request_rule":true`
			}
			if !strings.Contains(output.String(), want) {
				t.Fatalf("missing %s in %q", want, &output)
			}
		})
	}
}

func TestBranchRuleIncompleteEvidence(t *testing.T) {
	cases := []struct {
		name   string
		code   int
		header http.Header
		body   string
	}{
		{name: "null array", code: http.StatusOK, body: "null"},
		{name: "null row", code: http.StatusOK, body: "[null]"},
		{name: "missing type", code: http.StatusOK, body: "[{}]"},
		{name: "duplicate type", code: http.StatusOK, body: `[{"type":"pull_request","type":"update"}]`},
		{name: "trailing data", code: http.StatusOK, body: fixtureEmpty + "{}"},
		{name: "oversize", code: http.StatusOK, body: strings.Repeat(" ", maxResponseBytes) + fixtureEmpty},
		{name: "full page", code: http.StatusOK, body: "[" + strings.TrimSuffix(strings.Repeat(fixtureRule+",", pageSize), ",") + "]"},
		{name: "unknown paging", code: http.StatusOK, header: http.Header{"Link": {"malformed"}}, body: fixtureEmpty},
		{name: "partial content", code: http.StatusPartialContent, body: fixtureEmpty},
		{name: "unauthorized", code: http.StatusUnauthorized, body: fixtureToken},
		{name: "forbidden", code: http.StatusForbidden, body: fixtureToken},
		{name: "not found", code: http.StatusNotFound, body: fixtureToken},
		{name: "rate limited", code: http.StatusTooManyRequests, body: fixtureToken},
		{name: "redirect", code: http.StatusFound, header: http.Header{"Location": {"https://example.invalid/"}}, body: fixtureToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			transport := fixtureTransport(func(*http.Request) (*http.Response, error) {
				return fixtureResponse(tc.code, tc.header, tc.body), nil
			})
			err := writeBranchRule(t.Context(), fixtureRepository, fixtureBranch, fixtureToken, transport, &output)
			if !errors.Is(err, errUnavailable) || output.Len() != 0 || strings.Contains(err.Error(), fixtureToken) {
				t.Fatalf("partial or private result: %v, %q", err, &output)
			}
		})
	}
}

func TestBranchRuleScopeAndCancellation(t *testing.T) {
	transport := fixtureTransport(func(req *http.Request) (*http.Response, error) {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		t.Fatal("unexpected request")
		return nil, nil
	})
	for _, branch := range []string{"refs/heads/main", "release/../main", "release%2Fmain", "main?filter=x", "main#other", "/main", "main//stable"} {
		if err := writeBranchRule(t.Context(), fixtureRepository, branch, "", transport, io.Discard); !errors.Is(err, errTarget) {
			t.Fatalf("invalid branch accepted: %q, %v", branch, err)
		}
	}
	if err := writeBranchRule(t.Context(), "../repository", fixtureBranch, "", transport, io.Discard); !errors.Is(err, errTarget) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := writeBranchRule(ctx, fixtureRepository, fixtureBranch, "", transport, io.Discard); !errors.Is(err, errUnavailable) {
		t.Fatal(err)
	}
}
