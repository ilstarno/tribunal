// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ingest

type sarifLog struct {
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}
