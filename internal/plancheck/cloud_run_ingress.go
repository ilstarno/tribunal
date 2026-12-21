// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	googleProvider         = "registry.terraform.io/hashicorp/google"
	cloudRunServiceType    = "google_cloud_run_v2_service"
	cloudRunIngressControl = "gcp-cloud-run-internal-ingress"
	cloudRunIngressField   = "ingress"
)

type cloudRunIngress string

const (
	cloudRunIngressInternal     cloudRunIngress = "INGRESS_TRAFFIC_INTERNAL_ONLY"
	cloudRunIngressLoadBalancer cloudRunIngress = "INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER"
	cloudRunIngressAll          cloudRunIngress = "INGRESS_TRAFFIC_ALL"
)

func WriteCloudRunIngress(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result{Version: reportVersion, Control: cloudRunIngressControl, Status: evaluateCloudRunIngress(p, address)})
}

func evaluateCloudRunIngress(p plan, address string) status {
	selected := selectResource(p, address, googleProvider, cloudRunServiceType)
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[cloudRunIngressField]) != 0 {
		return indeterminate
	}
	ingress, ok := snapshotjson.String(values[cloudRunIngressField])
	if !ok {
		return indeterminate
	}
	switch cloudRunIngress(ingress) {
	case cloudRunIngressInternal:
		return satisfied
	case cloudRunIngressLoadBalancer, cloudRunIngressAll:
		return violation
	default:
		return indeterminate
	}
}
