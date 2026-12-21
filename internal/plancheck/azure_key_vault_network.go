// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	azureKeyVaultType           = "azurerm_key_vault"
	azureKeyVaultNetworkControl = "azure-key-vault-public-network-disabled"
)

func WriteAzureKeyVaultNetwork(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	selected := selectResource(p, address, azureProvider, azureKeyVaultType)
	return json.MarshalWrite(out, result{
		Version: reportVersion, Control: azureKeyVaultNetworkControl,
		Status: plannedBoolean(selected, azurePublicNetworkEnabled, false),
	})
}
