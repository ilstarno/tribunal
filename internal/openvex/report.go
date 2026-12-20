// Project: Tribunal contributors
// Author: Indrit Zeqiri

package openvex

const (
	reportVersion = 1
	reportFormat  = "openvex-0.2.0"
	unverified    = "unverified"
)

type report struct {
	Version        int          `json:"version"`
	Format         string       `json:"format"`
	StatementCount int          `json:"statement_count"`
	Counts         statusCounts `json:"declared_status_counts"`
	Verification   string       `json:"verification"`
}

type statusCounts struct {
	NotAffected        int `json:"not_affected"`
	Affected           int `json:"affected"`
	Fixed              int `json:"fixed"`
	UnderInvestigation int `json:"under_investigation"`
}

func (c *statusCounts) add(value status) {
	switch value {
	case notAffected:
		c.NotAffected++
	case affected:
		c.Affected++
	case fixed:
		c.Fixed++
	case underInvestigation:
		c.UnderInvestigation++
	}
}
