// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ingest

type sarifArtifact struct {
	URI   string `json:"uri"`
	Base  string `json:"uriBaseId"`
	Index *int   `json:"index"`
}
