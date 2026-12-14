// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

type diagnostic struct {
	ExecutableSHA256 string `json:"executable_sha256"`
	Version          int    `json:"version"`
	Checkout         string `json:"checkout"`
	Status           string `json:"status"`
}
