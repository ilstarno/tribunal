// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "errors"

const (
	maxCheckoutBytes = 64 << 20
	maxCheckoutFiles = 4096
	maxEntries       = 32000
	maxDepth         = 32
	directoryBatch   = 64
	gitDirectory     = ".git"
	vendorDirectory  = "vendor"
	testSuffix       = "_test.go"
)

var (
	errCheckoutLimit = errors.New("checkout exceeds scan limits")
	errSourceChanged = errors.New("source changed or is not a regular file")
)
