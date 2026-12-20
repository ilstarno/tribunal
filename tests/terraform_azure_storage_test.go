// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	azStorageCommand = "check-terraform-azure-storage-network"
	azStorageAddress = "module.store.azurerm_storage_account.example[0]"
	azStoragePlan    = `{"format_version":"1.2","complete":true,"errored":false,"variables":{"opaque":{"value":"never-echo-this"}},"resource_changes":[{"address":"module.store.azurerm_storage_account.example[0]","mode":"managed","type":"azurerm_storage_account","provider_name":"registry.terraform.io/hashicorp/azurerm","change":{"actions":["update"],"after":{"public_network_access_enabled":false,"allow_nested_items_to_be_public":true},"after_unknown":{"id":true}}}]}`
	azStorageOutput  = `{"version":1,"control":"azure-storage-public-network-disabled","status":"`
)

func TestAzureStorageNetworkPlan(t *testing.T) {
	args := []string{azStorageCommand, azStorageAddress}
	cases := []struct{ name, from, to, status string }{
		{"disabled", "", "", "satisfied"},
		{"enabled", `"public_network_access_enabled":false`, `"public_network_access_enabled":true`, "violation"},
		{"missing", `"public_network_access_enabled":false,`, "", "indeterminate"},
		{"null", `"public_network_access_enabled":false`, `"public_network_access_enabled":null`, "indeterminate"},
		{"not boolean", `"public_network_access_enabled":false`, `"public_network_access_enabled":"false"`, "indeterminate"},
		{"conflicting boolean", `"id":true`, `"public_network_access_enabled":true`, "indeterminate"},
		{"new enum", `"public_network_access_enabled":false`, `"public_network_access":"Disabled"`, "indeterminate"},
		{"new enum and legacy", `"public_network_access_enabled":false`, `"public_network_access_enabled":false,"public_network_access":"SecuredByPerimeter"`, "indeterminate"},
		{"new enum unknown", `"id":true`, `"public_network_access":true`, "indeterminate"},
		{"wrong address", azStorageAddress, "module.different.azurerm_storage_account.example[0]", "indeterminate"},
		{"wrong provider", "hashicorp/azurerm", "untrusted/azurerm", "indeterminate"},
		{"wrong resource", `"type":"azurerm_storage_account"`, `"type":"azurerm_storage_container"`, "indeterminate"},
		{"wrong mode", `"mode":"managed"`, `"mode":"data"`, "indeterminate"},
		{"delete", `["update"]`, `["delete"]`, "indeterminate"},
		{"deferred", `"resource_changes":`, `"deferred_changes":[{}],"resource_changes":`, "indeterminate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(azStoragePlan, tc.from, tc.to, 1)
			if got := strings.TrimSpace(runOK(t, args, input)); got != azStorageOutput+tc.status+`"}` {
				t.Fatalf("unexpected status %s", got)
			}
		})
	}
	for _, input := range []string{azStoragePlan + "{}", `{"ignored":{"x":true,"x":false}}`, "{\"x\":\"\xff\"}"} {
		runRejected(t, args, input)
	}
}
