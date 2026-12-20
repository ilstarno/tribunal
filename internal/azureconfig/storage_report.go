// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/v4"

type verdict string

const (
	satisfied     verdict = "satisfied"
	violates      verdict = "violation"
	indeterminate verdict = "indeterminate"
)

type storageReport struct {
	Version int     `json:"version"`
	Control string  `json:"control"`
	Source  string  `json:"source"`
	Status  verdict `json:"status"`
}

func storageStatus(properties *armstorage.AccountProperties) verdict {
	if properties == nil || properties.PublicNetworkAccess == nil {
		return indeterminate
	}
	switch *properties.PublicNetworkAccess {
	case armstorage.PublicNetworkAccessDisabled:
		return satisfied
	case armstorage.PublicNetworkAccessEnabled:
		return violates
	default:
		return indeterminate
	}
}
