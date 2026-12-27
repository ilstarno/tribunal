// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const (
	maxBundleCases = 6
	bundleDepth    = maxDepth + 3
	MaxBundleBytes = maxBundleCases*maxInputBytes + 4096
)

type bundleInput struct {
	Version uint32       `json:"version"`
	Cases   []bundleCase `json:"cases"`
}
