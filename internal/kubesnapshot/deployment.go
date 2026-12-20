// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"regexp"
	"strings"
)

const (
	apiVersion          = "apps/v1"
	deploymentKind      = "Deployment"
	reportVersion       = 1
	networkControl      = "kubernetes-deployment-host-network-disabled"
	snapshotSource      = "kubernetes-deployment-snapshot"
	dnsLabelPattern     = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	dnsSubdomainPattern = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	hostNetworkField    = "hostNetwork"
	containersField     = "containers"
	maxLabelBytes       = 63
	maxSubdomainBytes   = 253
)

var (
	dnsLabel     = regexp.MustCompile(dnsLabelPattern)
	dnsSubdomain = regexp.MustCompile(dnsSubdomainPattern)
	errScope     = errors.New("invalid Kubernetes namespace or Deployment name")
	errSnapshot  = errors.New("invalid or mismatched Kubernetes Deployment snapshot")
)

type deployment struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
	Spec struct {
		Selector struct {
			MatchLabels      map[string]string `json:"matchLabels"`
			MatchExpressions []struct {
				Key      string `json:"key"`
				Operator string `json:"operator"`
			} `json:"matchExpressions"`
		} `json:"selector"`
		Template struct {
			Spec map[string]jsontext.Value `json:"spec"`
		} `json:"template"`
	} `json:"spec"`
}

func WriteDeploymentHostNetwork(ctx context.Context, namespace, name string, in io.Reader, out io.Writer) error {
	if !validLabel(namespace) || len(name) > maxSubdomainBytes || !dnsSubdomain.MatchString(name) {
		return errScope
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := readSnapshot(in)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	report, err := classifyDeployment(raw, namespace, name)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func classifyDeployment(raw []byte, namespace, name string) (networkReport, error) {
	var value deployment
	if json.Unmarshal(raw, &value) != nil || value.APIVersion != apiVersion || value.Kind != deploymentKind ||
		value.Metadata.Name != name || value.Metadata.Namespace != namespace {
		return networkReport{}, errSnapshot
	}
	if len(value.Spec.Selector.MatchLabels) == 0 && len(value.Spec.Selector.MatchExpressions) == 0 {
		return networkReport{}, errSnapshot
	}
	for _, expression := range value.Spec.Selector.MatchExpressions {
		if expression.Key == "" || expression.Operator == "" {
			return networkReport{}, errSnapshot
		}
	}
	return classifyPodTemplate(value.Spec.Template.Spec)
}

func classifyPodTemplate(fields map[string]jsontext.Value) (networkReport, error) {
	for name := range fields {
		if name != hostNetworkField && strings.EqualFold(name, hostNetworkField) {
			return networkReport{}, errSnapshot
		}
	}
	var containers []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(fields[containersField], &containers) != nil || len(containers) == 0 {
		return networkReport{}, errSnapshot
	}
	seen := make(map[string]struct{}, len(containers))
	for _, container := range containers {
		if !validLabel(container.Name) {
			return networkReport{}, errSnapshot
		}
		if _, exists := seen[container.Name]; exists {
			return networkReport{}, errSnapshot
		}
		seen[container.Name] = struct{}{}
	}
	return reportHostNetwork(fields[hostNetworkField])
}

func validLabel(value string) bool {
	return len(value) <= maxLabelBytes && dnsLabel.MatchString(value)
}
