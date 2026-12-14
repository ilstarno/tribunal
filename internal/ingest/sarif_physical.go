// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ingest

type sarifPhysical struct {
	Artifact sarifArtifact `json:"artifactLocation"`
	Region   sarifRegion   `json:"region"`
}
