// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestStorageOutboundScope(t *testing.T) {
	target := testTarget(t)
	endpoint := armEndpoint + target.escapedPath() + "?" + storageVersionQuery
	transport := storageTransport{target: target, next: fakeRoundTripper(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, nil
	})}
	for _, tc := range []struct{ method, endpoint string }{
		{http.MethodPost, endpoint},
		{http.MethodGet, endpoint + "&$expand=geoReplicationStats"},
		{http.MethodGet, armEndpoint + target.escapedPath() + "/listKeys?" + storageVersionQuery},
		{http.MethodGet, "https://example.invalid" + target.escapedPath() + "?" + storageVersionQuery},
	} {
		req, err := http.NewRequestWithContext(t.Context(), tc.method, tc.endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := transport.RoundTrip(req); !errors.Is(err, errUnavailable) {
			t.Fatal(err)
		}
	}
}

func TestStorageRejectsAmbientCredentialsAndInvalidScope(t *testing.T) {
	t.Setenv(sdkLogEnv, "")
	t.Setenv("AZURE_CLIENT_SECRET", testToken)
	t.Setenv(tokenEnvironment, "")
	t.Setenv(expiryEnvironment, "")
	if err := WriteStorageAccount(t.Context(), testSubscription, testGroup, testAccount, io.Discard); !errors.Is(err, errCredentials) {
		t.Fatal(err)
	}
	if err := WriteStorageAccount(t.Context(), testSubscription, testGroup+"/else", testAccount, io.Discard); !errors.Is(err, errTarget) {
		t.Fatal(err)
	}
}

func TestStorageRejectsSDKLogging(t *testing.T) {
	t.Setenv(sdkLogEnv, sdkLogAll)
	if err := WriteStorageAccount(t.Context(), testSubscription, testGroup, testAccount, io.Discard); !errors.Is(err, errSDKLogging) {
		t.Fatal(err)
	}
}

func FuzzStorageIdentityResponse(f *testing.F) {
	f.Add(testResource + `{}}`)
	f.Add(testResource + `{}}{}`)
	f.Add(`{"id":"different"}`)
	path := storageTarget{sub: testSubscription, group: testGroup, account: testAccount}.path()
	f.Fuzz(func(t *testing.T, raw string) {
		if matchesStorageResponse([]byte(raw), path) && matchesStorageResponse([]byte(raw+raw), path) {
			t.Fatal("accepted trailing JSON value")
		}
	})
}
