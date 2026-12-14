// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

type Dependency struct {
	Ecosystem Ecosystem `json:"ecosystem"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	Locator   string    `json:"locator"`
	Evidence  Evidence  `json:"evidence"`
}
