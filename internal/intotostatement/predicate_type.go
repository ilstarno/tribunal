// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	maxPredicateTypeBytes = 2048
	uriSchemePattern      = `[a-z][a-z0-9+.-]*`
	uriEscapedPattern     = `%[a-fA-F0-9]{2}`
	uriAuthorityPattern   = `(//([A-Za-z0-9._~!$&'()*+,;=:@\[\]-]|` + uriEscapedPattern + `)*)?`
	uriPathPattern        = `([A-Za-z0-9._~!$&'()*+,;=:@/-]|` + uriEscapedPattern + `)*`
	uriQueryPattern       = `([A-Za-z0-9._~!$&'()*+,;=:@/?-]|` + uriEscapedPattern + `)*`
	predicateTypePattern  = `^` + uriSchemePattern + `:` + uriAuthorityPattern + uriPathPattern +
		`(\?` + uriQueryPattern + `)?(#` + uriQueryPattern + `)?$`
	httpScheme  = "http"
	httpsScheme = "https"
)

var uriPattern = regexp.MustCompile(predicateTypePattern)

func ValidTypeURI(value string) bool {
	if len(value) > maxPredicateTypeBytes || !uriPattern.MatchString(value) {
		return false
	}
	uri, err := url.Parse(value)
	if err != nil || !uri.IsAbs() || (uri.Host == "" && uri.Path == "" && uri.Opaque == "") {
		return false
	}
	_, suffix, _ := strings.Cut(value, ":")
	if !validAuthority(suffix) {
		return false
	}
	switch uri.Scheme {
	case httpScheme, httpsScheme:
		return uri.Hostname() != ""
	default:
		return true
	}
}

func validAuthority(suffix string) bool {
	hier, hasAuthority := strings.CutPrefix(suffix, "//")
	if !hasAuthority {
		return true
	}
	authorityEnd := strings.IndexAny(hier, "/?#")
	if authorityEnd >= 0 {
		hier = hier[:authorityEnd]
	}
	return hier == strings.ToLower(hier)
}
