// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import "regexp"

const (
	dnsLabelPattern     = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	dnsSubdomainPattern = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	maxLabelBytes       = 63
	maxSubdomainBytes   = 253
)

var (
	dnsLabel     = regexp.MustCompile(dnsLabelPattern)
	dnsSubdomain = regexp.MustCompile(dnsSubdomainPattern)
)

type DeploymentScope struct {
	namespace string
	name      string
}

func NewDeploymentScope(namespace, name string) (DeploymentScope, error) {
	scope := DeploymentScope{namespace: namespace, name: name}
	if !scope.valid() {
		return DeploymentScope{}, ErrScope
	}
	return scope, nil
}

func (s DeploymentScope) Namespace() string { return s.namespace }

func (s DeploymentScope) Name() string { return s.name }

func (s DeploymentScope) valid() bool {
	return validLabel(s.namespace) && len(s.name) <= maxSubdomainBytes && dnsSubdomain.MatchString(s.name)
}

func validLabel(value string) bool {
	return len(value) <= maxLabelBytes && dnsLabel.MatchString(value)
}
