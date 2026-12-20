// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gcsconfig

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ilstarno/tribunal/internal/publicaccess"
	"google.golang.org/api/option"
	"google.golang.org/api/storage/v1"
)

const (
	bucketEndpoint        = "https://storage.googleapis.com/storage/v1/"
	bucketFields          = "name,projectNumber,iamConfiguration(publicAccessPrevention)"
	bucketProjection      = "noAcl"
	tokenEnvironment      = "TRIBUNAL_GCP_ACCESS_TOKEN"
	clientCertEnvironment = "GOOGLE_API_USE_CLIENT_CERTIFICATE"
	requestBudget         = 10 * time.Second
	maxHeaderBytes        = 32 << 10
	maxResponseBytes      = 64 << 10
	maxTokenBytes         = 8192
	reportVersion         = 1
	bucketControl         = "gcp-storage-bucket-public-access-prevention"
	bucketEvidence        = "gcp-storage-bucket-settings"
)

var (
	errTarget      = errors.New("invalid Cloud Storage bucket name or expected project number")
	errCredentials = errors.New("explicit Tribunal Google Cloud access token required; client certificates must be disabled")
	errUnavailable = errors.New("Cloud Storage bucket configuration unavailable or invalid")
)

type bucketReport struct {
	Version int                 `json:"version"`
	Control string              `json:"control"`
	Source  string              `json:"source"`
	Status  publicaccess.Status `json:"status"`
}

func WriteBucket(ctx context.Context, bucket, project string, out io.Writer) error {
	protocols := &http.Protocols{}
	protocols.SetHTTP1(true)
	transport := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: requestBudget}).DialContext,
		TLSHandshakeTimeout: requestBudget, MaxResponseHeaderBytes: maxHeaderBytes,
		Protocols: protocols, DisableKeepAlives: true, DisableCompression: true,
	}
	defer transport.CloseIdleConnections()
	return writeBucket(ctx, bucket, project, os.Getenv(tokenEnvironment), os.Getenv(clientCertEnvironment), transport, out)
}

func writeBucket(ctx context.Context, bucket, project, token, clientCert string, next http.RoundTripper, out io.Writer) error {
	expected, err := strconv.ParseUint(project, 10, 64)
	if !validBucket(bucket) || err != nil || expected == 0 || strconv.FormatUint(expected, 10) != project {
		return errTarget
	}
	if !validToken(token) || strings.EqualFold(clientCert, "true") {
		return errCredentials
	}
	ctx, cancel := context.WithTimeout(ctx, requestBudget)
	defer cancel()
	transport := &bucketTransport{next: next, bucket: bucket, project: project, token: token}
	client := &http.Client{Transport: transport, Timeout: requestBudget,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	service, err := storage.NewService(ctx, option.WithHTTPClient(client), option.WithEndpoint(bucketEndpoint), option.WithTelemetryDisabled(), option.WithLogger(slog.New(slog.DiscardHandler)))
	if err != nil {
		return errUnavailable
	}
	_, err = service.Buckets.Get(bucket).Projection(bucketProjection).Fields(bucketFields).Context(ctx).Do()
	if err != nil || !transport.valid {
		return errUnavailable
	}
	return json.MarshalWrite(out, bucketReport{reportVersion, bucketControl, bucketEvidence, transport.status})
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
