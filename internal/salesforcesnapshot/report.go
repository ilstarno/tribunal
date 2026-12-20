// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

type status string

const (
	satisfied status = "satisfied"
	violation status = "violation"
)

type report struct {
	Version int    `json:"version"`
	Control string `json:"control"`
	Source  string `json:"source"`
	Status  status `json:"status"`
}

func modifyAllDataReport(granted bool) report {
	r := report{Version: reportVersion, Control: modifyAllDataControl, Source: snapshotSource, Status: satisfied}
	if granted {
		r.Status = violation
	}
	return r
}
