// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

type Finding struct {
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line uint32 `json:"line"`
}
