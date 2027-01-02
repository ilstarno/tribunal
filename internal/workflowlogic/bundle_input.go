// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const (
	maxBundleCases         = 10
	bundleDepth            = maxDepth + 3
	maxBundleEnvelopeBytes = 4096
	MaxBundleBytes         = maxBundleCases*maxInputBytes + maxBundleEnvelopeBytes
)

type bundleInput struct {
	Version uint32       `json:"version"`
	Cases   []bundleCase `json:"cases"`
}
