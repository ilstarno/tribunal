// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

type matchBasis string

const (
	listedBasis matchBasis = "listed-version"
	semverBasis matchBasis = "semver-range"
)
