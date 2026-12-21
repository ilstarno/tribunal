// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"bytes"
	"encoding/json/v2"
	"strings"
	"testing"
)

const (
	webAppAddress  = "module.web.azurerm_linux_web_app.portal[0]"
	webAppBefore   = `"before":{"https_only":true}`
	webAppAfter    = `"after":{"https_only":true}`
	webAppMask     = `"after_unknown":{"default_hostname":true}`
	webAppResource = `{"address":"` + webAppAddress + `","mode":"managed","type":"` + azureLinuxWebAppType + `","provider_name":"` + azureProvider + `","change":{"actions":["update"],` + webAppBefore + "," + webAppAfter + "," + webAppMask + `}}`
	webAppPlan     = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[` + webAppResource + `]}`
)

func TestAzureWebAppHTTPS(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement string
		want                   status
	}{
		{"known enabled", webAppAfter, webAppAfter, satisfied},
		{"known disabled", webAppAfter, `"after":{"https_only":false}`, violation},
		{"before value only", webAppAfter, `"after":{}`, indeterminate},
		{"null", webAppAfter, `"after":{"https_only":null}`, indeterminate},
		{"string", webAppAfter, `"after":{"https_only":"true"}`, indeterminate},
		{"nested field", webAppAfter, `"after":{"site_config":[{"https_only":true}]}`, indeterminate},
		{"unknown overrides true", webAppMask, `"after_unknown":{"https_only":true}`, indeterminate},
		{"malformed mask marker", webAppMask, `"after_unknown":{"https_only":[]}`, indeterminate},
		{"malformed whole mask", webAppMask, `"after_unknown":true`, indeterminate},
		{"another provider", azureProvider, "registry.terraform.io/example/azurerm", indeterminate},
		{"windows web app", `"type":"` + azureLinuxWebAppType + `"`, `"type":"azurerm_windows_web_app"`, indeterminate},
		{"deployment slot", `"type":"` + azureLinuxWebAppType + `"`, `"type":"azurerm_linux_web_app_slot"`, indeterminate},
		{"another address", webAppAddress, "azurerm_linux_web_app.neighbor", indeterminate},
		{"deleted", `["update"]`, `["delete"]`, indeterminate},
		{"duplicate resource", webAppResource, webAppResource + "," + webAppResource, indeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(webAppPlan, tc.old, tc.replacement, 1)
			var out bytes.Buffer
			err := WriteAzureWebAppHTTPS(t.Context(), webAppAddress, strings.NewReader(raw), &out)
			var got result
			if err != nil || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil ||
				got != (result{Version: reportVersion, Control: azureWebAppHTTPSControl, Status: tc.want}) {
				t.Fatalf("wanted %s, got %q (%v)", tc.want, out.String(), err)
			}
		})
	}
}

func TestAzureWebAppHTTPSRejectsMalformed(t *testing.T) {
	for _, raw := range []string{
		webAppPlan + "{}",
		strings.Replace(webAppPlan, webAppAfter, `"after":{"https_only":true,"https_only":false}`, 1),
	} {
		var out bytes.Buffer
		if err := WriteAzureWebAppHTTPS(t.Context(), webAppAddress, strings.NewReader(raw), &out); err == nil || out.Len() != 0 {
			t.Fatalf("malformed plan: output=%q error=%v", out.String(), err)
		}
	}
}

func FuzzAzureWebAppHTTPS(f *testing.F) {
	f.Add([]byte(webAppPlan))
	f.Add([]byte(strings.Replace(webAppPlan, webAppAfter, `"after":{"https_only":false}`, 1)))
	f.Add([]byte(strings.Replace(webAppPlan, webAppMask, `"after_unknown":{"https_only":true}`, 1)))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var out bytes.Buffer
		err := WriteAzureWebAppHTTPS(t.Context(), webAppAddress, bytes.NewReader(raw), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatal("rejected plan produced output")
			}
			return
		}
		var got result
		if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
			got.Version != reportVersion || got.Control != azureWebAppHTTPSControl {
			t.Fatalf("unexpected report %q: %v", out.Bytes(), err)
		}
		switch got.Status {
		case satisfied, violation, indeterminate:
		default:
			t.Fatalf("unexpected status %q", got.Status)
		}
	})
}
