// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/v4"
)

const (
	noRetry         = -1
	sdkLogEnv       = "AZURE_SDK_GO_LOGGING"
	sdkLogAll       = "all"
	storageControl  = "azure-storage-public-network-access"
	storageEvidence = "azure-storage-account-settings"
	reportVersion   = 1
)

var (
	errUnavailable = errors.New("Azure storage configuration unavailable or invalid")
	errSDKLogging  = errors.New("Azure SDK logging must be disabled for configuration collection")
	errTarget      = errors.New("invalid Azure subscription, resource group, or storage account name")
)

func WriteStorageAccount(ctx context.Context, sub, group, account string, out io.Writer) error {
	target, ok := parseStorageTarget(sub, group, account)
	if !ok {
		return errTarget
	}
	if os.Getenv(sdkLogEnv) == sdkLogAll {
		return errSDKLogging
	}
	cred, err := explicitStorageCredential()
	if err != nil {
		return err
	}
	protocols := &http.Protocols{}
	protocols.SetHTTP1(true)
	base := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: collectionBudget}).DialContext,
		TLSHandshakeTimeout: collectionBudget, MaxResponseHeaderBytes: maxHeaders,
		Protocols: protocols, DisableKeepAlives: true, DisableCompression: true,
	}
	defer base.CloseIdleConnections()
	return writeStorageAccount(ctx, target, cred, base, out)
}

func writeStorageAccount(ctx context.Context, target storageTarget, cred azcore.TokenCredential, base http.RoundTripper, out io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, collectionBudget)
	defer cancel()
	transport := &http.Client{
		Transport:     storageTransport{target: target, next: base},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       collectionBudget,
	}
	client, err := armstorage.NewAccountsClient(target.sub, cred, &arm.ClientOptions{
		DisableRPRegistration: true,
		ClientOptions: policy.ClientOptions{
			Cloud: cloud.Configuration{Services: map[cloud.ServiceName]cloud.ServiceConfiguration{
				cloud.ResourceManager: {Endpoint: armEndpoint, Audience: armAudience},
			}},
			Transport: transport, Retry: policy.RetryOptions{MaxRetries: noRetry},
			Telemetry: policy.TelemetryOptions{Disabled: true},
		},
	})
	if err != nil {
		return errUnavailable
	}
	settings, err := client.GetProperties(ctx, target.group, target.account, nil)
	if err != nil {
		return errUnavailable
	}
	return json.MarshalWrite(out, storageReport{Version: reportVersion, Control: storageControl, Source: storageEvidence, Status: storageStatus(settings.Properties)})
}
