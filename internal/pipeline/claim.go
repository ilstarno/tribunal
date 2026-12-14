// Project: Tribunal contributors
// Author: Indrit Zeqiri

package pipeline

type claim struct {
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line uint32 `json:"line"`
}
