// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

type Evidence string

const (
	Declared Evidence = "declared"
	Resolved Evidence = "resolved"
	Observed Evidence = "observed"
	SBOM     Evidence = "sbom"
)
