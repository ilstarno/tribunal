// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sapsnapshot

type status string

const (
	reportVersion              = 1
	betaDisabledControl        = "sap-btp-subaccount-beta-features-disabled"
	snapshotSource             = "sap-btp-subaccounts-cli-snapshot"
	satisfied           status = "satisfied"
	violation           status = "violation"
)

type report struct {
	Version int    `json:"version"`
	Control string `json:"control"`
	Source  string `json:"source"`
	Status  status `json:"status"`
}

func betaFeaturesReport(enabled bool) report {
	r := report{Version: reportVersion, Control: betaDisabledControl, Source: snapshotSource, Status: satisfied}
	if enabled {
		r.Status = violation
	}
	return r
}
