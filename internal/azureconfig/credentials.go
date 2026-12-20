// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
)

const (
	tokenEnvironment  = "TRIBUNAL_AZURE_ARM_ACCESS_TOKEN"
	expiryEnvironment = "TRIBUNAL_AZURE_ARM_TOKEN_EXPIRES_ON"
	maxTokenBytes     = 16 << 10
	unixBase          = 10
	unixBits          = 64
)

var errCredentials = errors.New("explicit Azure Resource Manager access token and future Unix expiry required")

type storageCredential struct{ token azcore.AccessToken }

func readStorageCredential(token, expiresOn string, now time.Time) (storageCredential, error) {
	unix, err := strconv.ParseInt(expiresOn, unixBase, unixBits)
	expires := time.Unix(unix, 0)
	if err != nil || !expires.After(now.Add(collectionBudget)) || len(token) == 0 || len(token) > maxTokenBytes {
		return storageCredential{}, errCredentials
	}
	for _, r := range token {
		if r < '!' || r > '~' {
			return storageCredential{}, errCredentials
		}
	}
	return storageCredential{token: azcore.AccessToken{Token: token, ExpiresOn: expires}}, nil
}

func explicitStorageCredential() (storageCredential, error) {
	return readStorageCredential(os.Getenv(tokenEnvironment), os.Getenv(expiryEnvironment), time.Now())
}

func (c storageCredential) GetToken(ctx context.Context, options policy.TokenRequestOptions) (azcore.AccessToken, error) {
	if ctx.Err() != nil || len(options.Scopes) != 1 || options.Scopes[0] != armScope ||
		options.TenantID != "" || options.Claims != "" || !c.token.ExpiresOn.After(time.Now()) {
		return azcore.AccessToken{}, errCredentials
	}
	return c.token, nil
}
