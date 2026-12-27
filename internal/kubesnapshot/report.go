// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import "github.com/ilstarno/tribunal/internal/kubeclient"

type status string
type basis string

const (
	reportVersion         = 1
	networkControl        = "kubernetes-deployment-host-network-disabled"
	snapshotSource        = "kubernetes-deployment-snapshot"
	satisfied      status = "satisfied"
	violation      status = "violation"
	explicit       basis  = "explicit"
	apiDefault     basis  = "api-default"
)

type networkReport struct {
	Version int    `json:"version"`
	Control string `json:"control"`
	Source  string `json:"source"`
	Status  status `json:"status"`
	Basis   basis  `json:"basis"`
}

func reportHostNetwork(flag kubeclient.BooleanDeclaration) (networkReport, error) {
	r := networkReport{Version: reportVersion, Control: networkControl, Source: snapshotSource}
	switch flag {
	case kubeclient.Omitted:
		r.Status, r.Basis = satisfied, apiDefault
	case kubeclient.ExplicitFalse:
		r.Status, r.Basis = satisfied, explicit
	case kubeclient.ExplicitTrue:
		r.Status, r.Basis = violation, explicit
	default:
		return networkReport{}, kubeclient.ErrSnapshot
	}
	return r, nil
}
