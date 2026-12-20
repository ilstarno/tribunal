// Project: Tribunal contributors
// Author: Indrit Zeqiri

package githubconfig

import (
	"errors"
	"net/http"
	"testing"
)

func TestOutboundTransportRejectsOtherRequests(t *testing.T) {
	transport := scopedTransport{path: fixturePath, next: fixtureTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("request escaped outbound policy")
		return nil, nil
	})}
	cases := []struct{ method, address string }{
		{http.MethodPost, apiBaseURL + fixturePath[1:] + "?" + pageQuery},
		{http.MethodGet, "https://example.invalid" + fixturePath + "?" + pageQuery},
		{http.MethodGet, apiBaseURL + "repos/example/other/rules/branches/release%2Fv1?" + pageQuery},
		{http.MethodGet, apiBaseURL + fixturePath[1:] + "?" + pageQuery + "&page=2"},
	}
	for _, tc := range cases {
		req, err := http.NewRequestWithContext(t.Context(), tc.method, tc.address, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := transport.RoundTrip(req); !errors.Is(err, errUnavailable) {
			t.Fatalf("unexpected transport outcome: %v", err)
		}
	}
}

func FuzzSingleBranchRulePage(f *testing.F) {
	f.Add(fixtureEmpty)
	f.Add("[" + fixtureRule + "]")
	f.Add("[null]")
	f.Fuzz(func(t *testing.T, input string) {
		if !validSinglePage([]byte(input)) {
			return
		}
		if validSinglePage([]byte(input + fixtureEmpty)) {
			t.Fatal("accepted trailing JSON value")
		}
	})
}
