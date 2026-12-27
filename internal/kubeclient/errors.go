// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import "errors"

var (
	ErrScope    = errors.New("invalid Kubernetes namespace or Deployment name")
	ErrSnapshot = errors.New("invalid or mismatched Kubernetes Deployment snapshot")
)
