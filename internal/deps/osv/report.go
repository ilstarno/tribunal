// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

const (
	reportVersion       = 1
	listedVersions      = "listed-versions-only"
	semverReportVersion = 2
	semverRanges        = "listed-versions-and-semver"
)

type report struct {
	Version        int              `json:"version"`
	Mode           string           `json:"mode"`
	SnapshotSHA256 string           `json:"snapshot_sha256"`
	Records        int              `json:"records"`
	Withdrawn      int              `json:"withdrawn"`
	Results        []result         `json:"results"`
	Coverage       *coverageSummary `json:"coverage,omitempty"`
}
