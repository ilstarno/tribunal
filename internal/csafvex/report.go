// Project: Tribunal contributors
// Author: Indrit Zeqiri

package csafvex

const (
	reportVersion = 1
	reportFormat  = "csaf-vex-2.0"
	unverified    = "unverified"
)

type report struct {
	Version            int          `json:"version"`
	Format             string       `json:"format"`
	VulnerabilityCount int          `json:"vulnerability_count"`
	Counts             statusCounts `json:"declared_status_counts"`
	Verification       string       `json:"verification"`
}

type statusCounts struct {
	Fixed              int `json:"fixed"`
	KnownAffected      int `json:"known_affected"`
	KnownNotAffected   int `json:"known_not_affected"`
	UnderInvestigation int `json:"under_investigation"`
}

func (c *statusCounts) add(other statusCounts) {
	c.Fixed += other.Fixed
	c.KnownAffected += other.KnownAffected
	c.KnownNotAffected += other.KnownNotAffected
	c.UnderInvestigation += other.UnderInvestigation
}

func (c *statusCounts) set(key string, count int) bool {
	switch key {
	case fixedKey:
		c.Fixed = count
	case knownAffectedKey:
		c.KnownAffected = count
	case knownNotAffectedKey:
		c.KnownNotAffected = count
	case underInvestigationKey:
		c.UnderInvestigation = count
	default:
		return false
	}
	return true
}
