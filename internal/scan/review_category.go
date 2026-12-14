// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

const (
	certificateCWE    = "CWE-295"
	certificateCWEURI = "https://cwe.mitre.org/data/definitions/295.html"
	digestCWE         = "CWE-328"
	digestCWEURI      = "https://cwe.mitre.org/data/definitions/328.html"
	inputCWE          = "CWE-242"
	inputCWEURI       = "https://cwe.mitre.org/data/definitions/242.html"
	keyStrengthCWE    = "CWE-326"
	keyStrengthCWEURI = "https://cwe.mitre.org/data/definitions/326.html"
)

type reviewCategory struct {
	ID        string `json:"id"`
	URI       string `json:"uri"`
	Condition string `json:"condition"`
}
