// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cloudflareconfig

import (
	"bytes"
	"io"
	"net/http"
)

const (
	zoneURLScheme  = "https"
	zoneURLHost    = "api.cloudflare.com"
	zonePathPrefix = "/client/v4/zones/"
	zonePathSuffix = "/settings/" + settingSSL
	bearerPrefix   = "Bearer "
)

type zoneTransport struct {
	next      http.RoundTripper
	zoneID    string
	token     string
	attempted bool
	valid     bool
	status    verdict
}

func (z *zoneTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if z.attempted || request == nil || !z.matches(request) {
		return nil, errUnavailable
	}
	z.attempted = true
	scoped := request.Clone(request.Context())
	scoped.Header = make(http.Header)
	scoped.Header.Set("Authorization", bearerPrefix+z.token)
	response, err := z.next.RoundTrip(scoped)
	if response != nil && response.Body != nil {
		defer response.Body.Close()
	}
	if err != nil || response == nil || response.Body == nil || response.StatusCode != http.StatusOK {
		return nil, errUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil || len(body) > maxResponseBytes {
		return nil, errUnavailable
	}
	z.status, z.valid = classifyZoneSSL(body)
	if !z.valid {
		return nil, errUnavailable
	}
	validated := *response
	validated.Body = io.NopCloser(bytes.NewReader(body))
	validated.ContentLength = int64(len(body))
	return &validated, nil
}

func (z *zoneTransport) matches(request *http.Request) bool {
	u := request.URL
	return u != nil && request.Method == http.MethodGet && request.RequestURI == "" && request.Body == nil && request.ContentLength == 0 &&
		u.Scheme == zoneURLScheme && u.Host == zoneURLHost && (request.Host == "" || request.Host == zoneURLHost) &&
		u.User == nil && u.Opaque == "" && u.Fragment == "" && u.RawFragment == "" && !u.ForceQuery && u.RawQuery == "" &&
		u.Path == zonePathPrefix+z.zoneID+zonePathSuffix && u.RawPath == ""
}
