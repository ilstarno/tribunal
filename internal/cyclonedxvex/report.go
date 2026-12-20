// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cyclonedxvex

const (
	reportVersion = 1
	reportProfile = "cyclonedx-vex-1.6"
	unverified    = "unverified"
)

type report struct {
	Version            int         `json:"version"`
	Profile            string      `json:"profile"`
	VulnerabilityCount int         `json:"vulnerability_count"`
	Counts             stateCounts `json:"declared_state_counts"`
	Assessment         string      `json:"assessment"`
}

type stateCounts struct {
	Resolved             int `json:"resolved"`
	ResolvedWithPedigree int `json:"resolved_with_pedigree"`
	Exploitable          int `json:"exploitable"`
	InTriage             int `json:"in_triage"`
	FalsePositive        int `json:"false_positive"`
	NotAffected          int `json:"not_affected"`
	NotStated            int `json:"not_stated"`
}

func (c *stateCounts) add(s state) bool {
	switch s {
	case resolved:
		c.Resolved++
	case resolvedWithPedigree:
		c.ResolvedWithPedigree++
	case exploitable:
		c.Exploitable++
	case inTriage:
		c.InTriage++
	case falsePositive:
		c.FalsePositive++
	case notAffected:
		c.NotAffected++
	case notStated:
		c.NotStated++
	default:
		return false
	}
	return true
}
