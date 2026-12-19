// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"encoding/xml"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

type Package struct {
	XMLName xml.Name  `xml:"review-package"`
	ID      string    `xml:"id,attr"`
	Version int       `xml:"version,attr"`
	Title   string    `xml:"title"`
	Scope   string    `xml:"scope"`
	Rules   []ruleRef `xml:"rule"`
}

type ruleRef struct {
	Ref string `xml:"ref,attr"`
}

func validatePackage(p Package, name string) bool {
	if p.XMLName.Space != "" || p.ID != name || !catalogID.MatchString(p.ID) || p.Version != Version ||
		strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Scope) == "" || len(p.Rules) == 0 {
		return false
	}
	for _, rule := range p.Rules {
		if !platform.ValidRule(rule.Ref) {
			return false
		}
	}
	return true
}
