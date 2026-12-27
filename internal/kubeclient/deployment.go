// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

type Deployment struct {
	containerCount int
	hostNetwork    BooleanDeclaration
}

func (d Deployment) ContainerCount() int { return d.containerCount }

func (d Deployment) HostNetwork() BooleanDeclaration { return d.hostNetwork }
