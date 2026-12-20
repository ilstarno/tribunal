// Project: Tribunal contributors
// Author: Indrit Zeqiri

package githubconfig

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"time"
)

const (
	pageSize         = 100
	pageQuery        = "per_page=100"
	headerLink       = "Link"
	apiVersionHeader = "X-GitHub-Api-Version"
	apiVersion       = "2026-03-10"
	maxResponseBytes = 1 << 20
	maxHeaderBytes   = 32 << 10
	collectionBudget = 10 * time.Second
)

type scopedTransport struct {
	path string
	next http.RoundTripper
}

func (t scopedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if req.Method != http.MethodGet || u == nil || u.Scheme != apiScheme || u.Host != apiHost ||
		u.User != nil || u.Fragment != "" || u.Opaque != "" || u.ForceQuery ||
		req.RequestURI != "" || (req.Body != nil && req.Body != http.NoBody) || u.EscapedPath() != t.path || u.RawQuery != pageQuery ||
		(req.Host != "" && req.Host != apiHost) {
		return nil, errUnavailable
	}
	req = req.Clone(req.Context())
	req.Header.Set(apiVersionHeader, apiVersion)
	resp, err := t.next.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil {
		return nil, errUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(resp.Header.Values(headerLink)) > 0 {
		return nil, errUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(raw) > maxResponseBytes || !validSinglePage(raw) {
		return nil, errUnavailable
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	resp.ContentLength = int64(len(raw))
	return resp, nil
}

func validSinglePage(raw []byte) bool {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.ReadToken()
	if err != nil || token.Kind() != jsontext.KindBeginArray {
		return false
	}
	for count := 0; decoder.PeekKind() != jsontext.KindEndArray; count++ {
		if count >= pageSize-1 || decoder.PeekKind() != jsontext.KindBeginObject {
			return false
		}
		var rule struct {
			Type string `json:"type"`
		}
		if err := json.UnmarshalDecode(decoder, &rule); err != nil || rule.Type == "" {
			return false
		}
	}
	if _, err := decoder.ReadToken(); err != nil {
		return false
	}
	_, err = decoder.ReadToken()
	return err == io.EOF
}
