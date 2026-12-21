// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	azureLinuxWebAppType    = "azurerm_linux_web_app"
	azureWebAppHTTPSControl = "azure-linux-web-app-https-only"
	azureHTTPSOnly          = "https_only"
)

func WriteAzureWebAppHTTPS(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	selected := selectResource(p, address, azureProvider, azureLinuxWebAppType)
	return json.MarshalWrite(out, result{
		Version: reportVersion, Control: azureWebAppHTTPSControl,
		Status: plannedBoolean(selected, azureHTTPSOnly, true),
	})
}
