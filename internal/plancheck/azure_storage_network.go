// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	azureProvider       = "registry.terraform.io/hashicorp/azurerm"
	azureStorageType    = "azurerm_storage_account"
	azureNetworkControl = "azure-storage-public-network-disabled"
	azureNetworkLegacy  = "public_network_access_enabled"
	azureNetworkMode    = "public_network_access"
)

func WriteAzureStorageNetwork(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result{Version: reportVersion, Control: azureNetworkControl, Status: evaluateAzureStorageNetwork(p, address)})
}

func evaluateAzureStorageNetwork(p plan, address string) status {
	candidate := selectResource(p, address, azureProvider, azureStorageType)
	if candidate == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(candidate.Change)
	if !ok || len(unknowns[azureNetworkLegacy]) != 0 || len(values[azureNetworkMode]) != 0 || len(unknowns[azureNetworkMode]) != 0 {
		return indeterminate
	}
	switch values[azureNetworkLegacy].Kind() {
	case falseKind:
		return satisfied
	case trueKind:
		return violation
	default:
		return indeterminate
	}
}
