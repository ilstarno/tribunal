// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

const (
	vaultAddress      = "module.secrets.azurerm_key_vault.service[0]"
	vaultPlanPrefix   = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[`
	vaultResource     = `{"address":"` + vaultAddress + `","mode":"managed","type":"azurerm_key_vault","provider_name":"` + azureProvider + `","change":{"actions":["update"],"after":{"public_network_access_enabled":false,"network_acls":[{"bypass":"AzureServices","default_action":"Deny"}],"name":"synthetic-private-name"},"after_unknown":{"vault_uri":true}}}`
	vaultPlanSuffix   = `]}`
	vaultPlan         = vaultPlanPrefix + vaultResource + vaultPlanSuffix
	vaultDisabled     = `"public_network_access_enabled":false`
	vaultEnabled      = `"public_network_access_enabled":true`
	vaultReportPrefix = `{"version":1,"control":"` + azureKeyVaultNetworkControl + `","status":"`
	vaultReportSuffix = `"}`
)

func TestAzureKeyVaultPlanNetwork(t *testing.T) {
	for _, tc := range []struct {
		name, old, new string
		want           status
	}{
		{"explicit disabled despite trusted bypass", "", "", satisfied},
		{"enabled despite firewall deny", vaultDisabled, vaultEnabled, violation},
		{"create", `["update"]`, `["create"]`, satisfied},
		{"no op", `["update"]`, `["no-op"]`, satisfied},
		{"absent", vaultDisabled + ",", "", indeterminate},
		{"null", vaultDisabled, `"public_network_access_enabled":null`, indeterminate},
		{"string not boolean", vaultDisabled, `"public_network_access_enabled":"false"`, indeterminate},
		{"nested field not substitute", vaultDisabled, `"nested":{` + vaultDisabled + `}`, indeterminate},
		{"unknown overrides disabled", `"vault_uri":true`, vaultEnabled, indeterminate},
		{"unexpected selected marker not known", `"vault_uri":true`, vaultDisabled, indeterminate},
		{"unknown mask has wrong shape", `{"vault_uri":true}`, `true`, indeterminate},
		{"another provider", azureProvider, "registry.terraform.io/example/azurerm", indeterminate},
		{"storage not vault", `"type":"azurerm_key_vault"`, `"type":"azurerm_storage_account"`, indeterminate},
		{"secret not vault", `"type":"azurerm_key_vault"`, `"type":"azurerm_key_vault_secret"`, indeterminate},
		{"data lookup not managed", `"mode":"managed"`, `"mode":"data"`, indeterminate},
		{"another address", vaultAddress, "azurerm_key_vault.neighbor", indeterminate},
		{"delete", `["update"]`, `["delete"]`, indeterminate},
		{"replacement", `["update"]`, `["create","delete"]`, indeterminate},
		{"deposed", `"mode":"managed"`, `"mode":"managed","deposed":"old"`, indeterminate},
		{"incomplete", `"complete":true`, `"complete":false`, indeterminate},
		{"errored", `"errored":false`, `"errored":true`, indeterminate},
		{"deferred", `"complete":true`, `"complete":true,"deferred_changes":[{}]`, indeterminate},
		{"duplicate address", vaultResource, vaultResource + "," + vaultResource, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := vaultPlan
			if tc.old != "" {
				raw = strings.Replace(raw, tc.old, tc.new, 1)
			}
			assertVaultPlan(t, raw, tc.want)
		})
	}
	neighbor := strings.Replace(vaultResource, vaultAddress, "azurerm_key_vault.neighbor", 1)
	target := strings.Replace(vaultResource, vaultDisabled, vaultEnabled, 1)
	assertVaultPlan(t, vaultPlanPrefix+neighbor+","+target+vaultPlanSuffix, violation)
}

func assertVaultPlan(t *testing.T, raw string, want status) {
	t.Helper()
	var out bytes.Buffer
	err := WriteAzureKeyVaultNetwork(t.Context(), vaultAddress, strings.NewReader(raw), &out)
	if err != nil || out.String() != vaultReportPrefix+string(want)+vaultReportSuffix {
		t.Fatalf("wanted %s, got %q (%v)", want, out.String(), err)
	}
}

func TestAzureKeyVaultPlanRejectsMalformedInput(t *testing.T) {
	for _, raw := range []string{
		"[]", vaultPlan + "{}", strings.Replace(vaultPlan, vaultDisabled, vaultDisabled+","+vaultEnabled, 1),
	} {
		var out bytes.Buffer
		if err := WriteAzureKeyVaultNetwork(t.Context(), vaultAddress, strings.NewReader(raw), &out); err == nil || out.Len() != 0 {
			t.Fatalf("malformed plan: output=%q error=%v", out.String(), err)
		}
	}
	var out bytes.Buffer
	if err := WriteAzureKeyVaultNetwork(t.Context(), "", strings.NewReader(vaultPlan), &out); !errors.Is(err, errAddress) || out.Len() != 0 {
		t.Fatalf("unselected address: output=%q error=%v", out.String(), err)
	}
}

func FuzzAzureKeyVaultPlan(f *testing.F) {
	f.Add([]byte(vaultPlan))
	f.Add([]byte(strings.Replace(vaultPlan, vaultDisabled, vaultEnabled, 1)))
	f.Add([]byte(vaultPlanPrefix + vaultPlanSuffix))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var out bytes.Buffer
		err := WriteAzureKeyVaultNetwork(t.Context(), vaultAddress, bytes.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid plan produced a report")
			}
			return
		}
		var got result
		if err := json.Unmarshal(out.Bytes(), &got); err != nil ||
			got.Version != reportVersion || got.Control != azureKeyVaultNetworkControl {
			t.Fatalf("unexpected report %s: %v", out.Bytes(), err)
		}
		switch got.Status {
		case satisfied, violation, indeterminate:
		default:
			t.Fatalf("unexpected result %s", got.Status)
		}
	})
}
