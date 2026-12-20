// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

const (
	accessBlockQuery = "publicAccessBlock"
	expectedOwner    = "X-Amz-Expected-Bucket-Owner"
	requestBudget    = 10 * time.Second
	maxHeaderBytes   = 32 << 10
	maxBodyBytes     = 32 << 10
)

type s3Transport struct {
	target s3Target
	next   http.RoundTripper
}

func (t s3Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !t.permitted(req) {
		return nil, errS3Unavailable
	}
	resp, err := t.next.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil {
		return nil, errS3Unavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errS3Unavailable
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil || len(raw) > maxBodyBytes || !accessBlockDocument(raw) {
		return nil, errS3Unavailable
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	resp.ContentLength = int64(len(raw))
	return resp, nil
}

func (t s3Transport) permitted(req *http.Request) bool {
	u := req.URL
	host := t.target.host()
	if req.Method != http.MethodGet || u == nil || u.Scheme != commercialScheme || u.Host != host ||
		u.User != nil || u.Fragment != "" || u.Opaque != "" || u.ForceQuery ||
		req.RequestURI != "" || (req.Body != nil && req.Body != http.NoBody) ||
		u.EscapedPath() != s3PathPrefix+t.target.bucket || (req.Host != "" && req.Host != host) {
		return false
	}
	values := req.Header.Values(expectedOwner)
	if len(values) != 1 || values[0] != t.target.owner {
		return false
	}
	switch u.RawQuery {
	case accessBlockQuery, accessBlockQuery + "=":
		return true
	default:
		return false
	}
}
