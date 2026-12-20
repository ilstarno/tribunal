// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"errors"
	"net/http"
	"testing"
)

func TestS3TransportRejectsRequestsOutsideBoundControl(t *testing.T) {
	target, ok := parseS3Target(s3FixtureRegion, s3FixtureBucket, s3FixtureOwner)
	if !ok {
		t.Fatal("invalid test fixture")
	}
	scope := s3Transport{target: target, next: fixtureTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("request escaped the permitted scope")
		return nil, nil
	})}
	base := commercialScheme + "://" + s3FixtureHost
	url := base + s3FixturePath + "?" + accessBlockQuery
	for _, tc := range []struct {
		method, endpoint, owner string
	}{
		{http.MethodPut, url, s3FixtureOwner},
		{http.MethodGet, "https://example.invalid" + s3FixturePath + "?" + accessBlockQuery, s3FixtureOwner},
		{http.MethodGet, base + "/other?" + accessBlockQuery, s3FixtureOwner},
		{http.MethodGet, url + "&location", s3FixtureOwner},
		{http.MethodGet, url, "999999999999"},
		{http.MethodGet, url, ""},
	} {
		req, err := http.NewRequestWithContext(t.Context(), tc.method, tc.endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set(expectedOwner, tc.owner)
		if _, err := scope.RoundTrip(req); !errors.Is(err, errS3Unavailable) {
			t.Fatal(err)
		}
	}
}

func FuzzAccessBlockDocument(f *testing.F) {
	f.Add(s3FixtureXML)
	f.Add(s3FixtureRoot + s3FixtureClose)
	f.Add(s3FixtureRoot + s3FixtureIgnore + s3FixtureIgnore + s3FixtureClose)
	f.Fuzz(func(t *testing.T, raw string) {
		if accessBlockDocument([]byte(raw)) && accessBlockDocument([]byte(raw+raw)) {
			t.Fatal("accepted multiple independent XML documents")
		}
	})
}
