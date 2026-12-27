// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import (
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	MaxSnapshotBytes = 1 << 20
	MaxSnapshotDepth = 48
)

type SnapshotClient struct {
	scope      DeploymentScope
	deployment Deployment
}

func NewSnapshotClient(ctx context.Context, scope DeploymentScope, in io.Reader) (*SnapshotClient, error) {
	if !scope.valid() {
		return nil, ErrScope
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if in == nil {
		return nil, ErrSnapshot
	}
	raw, ok := snapshotjson.Read(in, MaxSnapshotBytes, MaxSnapshotDepth)
	if !ok {
		return nil, ErrSnapshot
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	deployment, err := projectDeployment(raw, scope)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &SnapshotClient{scope: scope, deployment: deployment}, nil
}

func (c *SnapshotClient) GetDeployment(ctx context.Context, scope DeploymentScope) (Deployment, error) {
	if err := ctx.Err(); err != nil {
		return Deployment{}, err
	}
	if !scope.valid() {
		return Deployment{}, ErrScope
	}
	if c == nil || c.scope != scope {
		return Deployment{}, ErrSnapshot
	}
	return c.deployment, nil
}
