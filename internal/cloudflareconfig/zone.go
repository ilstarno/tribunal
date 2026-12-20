// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cloudflareconfig

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/zones"
)

const (
	zoneEndpoint     = "https://api.cloudflare.com/client/v4/"
	tokenEnvironment = "TRIBUNAL_CLOUDFLARE_API_TOKEN"
	requestBudget    = 10 * time.Second
	maxHeaderBytes   = 32 << 10
	maxResponseBytes = 64 << 10
	maxTokenBytes    = 8192
	zoneIDBytes      = 32
	reportVersion    = 1
	zoneControl      = "cloudflare-zone-origin-certificate-validation"
	zoneEvidence     = "cloudflare-zone-ssl-settings"
	settingSSL       = string(zones.SSLIDSSL)
)

var (
	errTarget      = errors.New("invalid Cloudflare zone ID")
	errCredentials = errors.New("explicit Tribunal Cloudflare API token required")
	errUnavailable = errors.New("Cloudflare zone SSL configuration unavailable or invalid")
)

type zoneReport struct {
	Version int     `json:"version"`
	Control string  `json:"control"`
	Source  string  `json:"source"`
	Status  verdict `json:"status"`
}

func WriteZoneSSL(ctx context.Context, zoneID string, out io.Writer) error {
	protocols := &http.Protocols{}
	protocols.SetHTTP1(true)
	transport := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: requestBudget}).DialContext,
		TLSHandshakeTimeout: requestBudget, MaxResponseHeaderBytes: maxHeaderBytes,
		Protocols: protocols, DisableKeepAlives: true, DisableCompression: true,
	}
	defer transport.CloseIdleConnections()
	return writeZoneSSL(ctx, zoneID, os.Getenv(tokenEnvironment), transport, out)
}

func writeZoneSSL(ctx context.Context, zoneID, token string, next http.RoundTripper, out io.Writer) error {
	if !validZoneID(zoneID) {
		return errTarget
	}
	if !validToken(token) {
		return errCredentials
	}
	ctx, cancel := context.WithTimeout(ctx, requestBudget)
	defer cancel()
	guard := &zoneTransport{next: next, zoneID: zoneID, token: token}
	client := &http.Client{Transport: guard, Timeout: requestBudget,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	service := zones.NewSettingService(option.WithHTTPClient(client), option.WithBaseURL(zoneEndpoint), option.WithMaxRetries(0))
	var params zones.SettingGetParams
	params.ZoneID.Value = zoneID
	params.ZoneID.Present = true
	_, err := service.Get(ctx, settingSSL, params)
	if err != nil || !guard.valid {
		return errUnavailable
	}
	return json.MarshalWrite(out, zoneReport{Version: reportVersion, Control: zoneControl, Source: zoneEvidence, Status: guard.status})
}

func validZoneID(value string) bool {
	if len(value) != zoneIDBytes {
		return false
	}
	for _, ch := range value {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return false
		}
	}
	return true
}

func validToken(value string) bool {
	if len(value) == 0 || len(value) > maxTokenBytes {
		return false
	}
	for _, ch := range value {
		if ch < '!' || ch > '~' {
			return false
		}
	}
	return true
}
