// Project: Tribunal contributors
// Author: Indrit Zeqiri

package semver

const componentCount = 3

type Version struct {
	core       [componentCount]string
	prerelease string
}
