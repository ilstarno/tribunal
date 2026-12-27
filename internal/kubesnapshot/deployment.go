// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/kubeclient"
)

type deploymentReader interface {
	GetDeployment(context.Context, kubeclient.DeploymentScope) (kubeclient.Deployment, error)
}

func WriteDeploymentHostNetwork(ctx context.Context, namespace, name string, in io.Reader, out io.Writer) error {
	scope, err := kubeclient.NewDeploymentScope(namespace, name)
	if err != nil {
		return err
	}
	client, err := kubeclient.NewSnapshotClient(ctx, scope, in)
	if err != nil {
		return err
	}
	return writeDeploymentHostNetwork(ctx, client, scope, out)
}

func writeDeploymentHostNetwork(ctx context.Context, client deploymentReader, scope kubeclient.DeploymentScope, out io.Writer) error {
	deployment, err := client.GetDeployment(ctx, scope)
	if err != nil {
		return err
	}
	report, err := reportHostNetwork(deployment.HostNetwork())
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}
