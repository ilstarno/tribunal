// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ilstarno/tribunal/internal/publicaccess"
)

const (
	s3ReportVersion = 1
	s3Control       = "aws-s3-bucket-public-access-block"
	s3Evidence      = "aws-s3-bucket-settings"
)

var (
	errAWSTarget      = errors.New("invalid AWS region, S3 bucket name, or expected account ID")
	errAWSCredentials = errors.New("explicit Tribunal AWS credentials required")
	errS3Unavailable  = errors.New("S3 bucket configuration unavailable or invalid")
)

type s3Report struct {
	Version int                 `json:"version"`
	Control string              `json:"control"`
	Source  string              `json:"source"`
	Status  publicaccess.Status `json:"status"`
}

func WriteS3Bucket(ctx context.Context, region, bucket, owner string, out io.Writer) error {
	transport := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: requestBudget}).DialContext,
		TLSHandshakeTimeout: requestBudget, MaxResponseHeaderBytes: maxHeaderBytes,
		ForceAttemptHTTP2: true, DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()
	return writeS3Bucket(ctx, region, bucket, owner, explicitCredentialProvider(), transport, out)
}

func writeS3Bucket(ctx context.Context, region, bucket, owner string, provider aws.CredentialsProvider, transport http.RoundTripper, out io.Writer) error {
	target, ok := parseS3Target(region, bucket, owner)
	if !ok {
		return errAWSTarget
	}
	ctx, cancel := context.WithTimeout(ctx, requestBudget)
	defer cancel()
	creds, err := provider.Retrieve(ctx)
	if err != nil || !creds.HasKeys() || creds.Expired() {
		return errAWSCredentials
	}
	httpClient := &http.Client{
		Transport:     s3Transport{target: target, next: transport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       requestBudget,
	}
	client := s3.New(s3.Options{
		Region: target.region, UsePathStyle: true, BaseEndpoint: aws.String(commercialScheme + "://" + target.host()),
		HTTPClient: httpClient, Retryer: aws.NopRetryer{},
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) { return creds, nil }),
	})
	response, err := client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{
		Bucket: aws.String(target.bucket), ExpectedBucketOwner: aws.String(target.owner),
	})
	if err != nil || response == nil || response.PublicAccessBlockConfiguration == nil {
		return errS3Unavailable
	}
	flags := response.PublicAccessBlockConfiguration
	status := publicaccess.Evaluate(
		publicaccess.Observe(flags.BlockPublicAcls), publicaccess.Observe(flags.IgnorePublicAcls),
		publicaccess.Observe(flags.BlockPublicPolicy), publicaccess.Observe(flags.RestrictPublicBuckets),
	)
	return json.MarshalWrite(out, s3Report{Version: s3ReportVersion, Control: s3Control, Source: s3Evidence, Status: status})
}
