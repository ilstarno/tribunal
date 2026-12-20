// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	collectionBudget = 10 * time.Second
	maxBodyBytes     = 1 << 20
	maxHeaders       = 32 << 10
	httpsScheme      = "https"
)

type storageTransport struct {
	target storageTarget
	next   http.RoundTripper
}

func (t storageTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if req.Method != http.MethodGet || u == nil || u.Scheme != httpsScheme || u.Host != armHost ||
		u.User != nil || u.Fragment != "" || u.Opaque != "" || u.ForceQuery || req.RequestURI != "" ||
		(req.Body != nil && req.Body != http.NoBody) || u.Path != t.target.path() || u.EscapedPath() != t.target.escapedPath() ||
		u.RawQuery != storageVersionQuery || (req.Host != "" && req.Host != armHost) {
		return nil, errUnavailable
	}
	response, err := t.next.RoundTrip(req)
	if err != nil || response == nil || response.Body == nil {
		return nil, errUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errUnavailable
	}
	contents, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes+1))
	if err != nil || len(contents) > maxBodyBytes || !matchesStorageResponse(contents, t.target.path()) {
		return nil, errUnavailable
	}
	response.Body = io.NopCloser(bytes.NewReader(contents))
	response.ContentLength = int64(len(contents))
	return response, nil
}

func matchesStorageResponse(contents []byte, path string) bool {
	wire := struct {
		ID         string         `json:"id"`
		Properties jsontext.Value `json:"properties"`
	}{}
	if json.Unmarshal(contents, &wire) != nil || len(wire.ID) != len(path) || !strings.EqualFold(wire.ID, path) {
		return false
	}
	switch wire.Properties.Kind() {
	case jsontext.KindBeginObject, jsontext.KindNull, jsontext.KindInvalid:
		return true
	default:
		return false
	}
}
