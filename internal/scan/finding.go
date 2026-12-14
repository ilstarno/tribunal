// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

type finding struct {
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line int    `json:"line"`
}
