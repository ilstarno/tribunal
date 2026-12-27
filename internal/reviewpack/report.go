// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

type report struct {
	Version            int      `json:"version"`
	PackageID          string   `json:"package_id"`
	Revision           uint32   `json:"revision"`
	Digest             string   `json:"sha256"`
	RuleReferences     []string `json:"compiled_rule_references"`
	AdvisoryReferences []string `json:"advisory_references"`
	Activation         string   `json:"activation"`
}
