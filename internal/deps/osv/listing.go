// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

type listing struct {
	versions map[string]map[string]match
	ranges   bool
}
