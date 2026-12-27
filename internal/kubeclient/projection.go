// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	deploymentAPIVersion = "apps/v1"
	deploymentKind       = "Deployment"
	hostNetworkField     = "hostNetwork"
	containersField      = "containers"
)

type deploymentProjection struct {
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
			Spec jsontext.Value `json:"spec"`
		} `json:"template"`
	} `json:"spec"`
}

func projectDeployment(raw jsontext.Value, scope DeploymentScope) (Deployment, error) {
	var value deploymentProjection
	if json.Unmarshal(raw, &value) != nil ||
		value.APIVersion != deploymentAPIVersion || value.Kind != deploymentKind ||
		value.Metadata.Name != scope.name || value.Metadata.Namespace != scope.namespace {
		return Deployment{}, ErrSnapshot
	}
	if len(value.Spec.Selector.MatchLabels) == 0 && len(value.Spec.Selector.MatchExpressions) == 0 {
		return Deployment{}, ErrSnapshot
	}
	for _, expression := range value.Spec.Selector.MatchExpressions {
		if len(expression.Key) == 0 || len(expression.Operator) == 0 {
			return Deployment{}, ErrSnapshot
		}
	}
	return projectPodTemplate(value.Spec.Template.Spec)
}

func projectPodTemplate(raw jsontext.Value) (Deployment, error) {
	fields, ok := snapshotjson.Object(raw, hostNetworkField, containersField)
	if !ok {
		return Deployment{}, ErrSnapshot
	}
	var containers []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(fields[containersField], &containers) != nil || len(containers) == 0 {
		return Deployment{}, ErrSnapshot
	}
	seen := make(map[string]struct{}, len(containers))
	for _, container := range containers {
		if !validLabel(container.Name) {
			return Deployment{}, ErrSnapshot
		}
		if _, exists := seen[container.Name]; exists {
			return Deployment{}, ErrSnapshot
		}
		seen[container.Name] = struct{}{}
	}
	hostNetwork, err := booleanDeclaration(fields[hostNetworkField])
	if err != nil {
		return Deployment{}, err
	}
	return Deployment{containerCount: len(containers), hostNetwork: hostNetwork}, nil
}
