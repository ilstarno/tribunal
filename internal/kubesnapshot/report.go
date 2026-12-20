// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import "encoding/json/jsontext"

type status string
type basis string

const (
	satisfied  status = "satisfied"
	violation  status = "violation"
	explicit   basis  = "explicit"
	apiDefault basis  = "api-default"
)

type networkReport struct {
	Version int    `json:"version"`
	Control string `json:"control"`
	Source  string `json:"source"`
	Status  status `json:"status"`
	Basis   basis  `json:"basis"`
}

func reportHostNetwork(flag jsontext.Value) (networkReport, error) {
	r := networkReport{Version: reportVersion, Control: networkControl, Source: snapshotSource}
	switch flag.Kind() {
	case jsontext.KindInvalid:
		r.Status, r.Basis = satisfied, apiDefault
	case jsontext.KindFalse:
		r.Status, r.Basis = satisfied, explicit
	case jsontext.KindTrue:
		r.Status, r.Basis = violation, explicit
	default:
		return networkReport{}, errSnapshot
	}
	return r, nil
}
