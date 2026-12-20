// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bytes"
	"encoding/json/jsontext"
	"net/url"
	"strings"

	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	packageURLMaxBytes  = 1024
	packageURLPrefix    = "pkg:"
	packageURLSlash     = "/"
	packageURLAt        = "@"
	packageURLAtEncoded = "%40"
	packageURLNPM       = "npm"
	packageURLPyPI      = "pypi"
	packageURLSuffixes  = "?#"
)

var (
	packageURLVersionEncoding = strings.NewReplacer("+", "%2B", "!", "%21")
)

type packageURL struct {
	ecosystem Ecosystem
	group     string
	name      string
	version   string
}

func parsePackageURL(raw string) (packageURL, bool) {
	if len(raw) > packageURLMaxBytes || !strings.HasPrefix(raw, packageURLPrefix) || strings.ContainsAny(raw, packageURLSuffixes) {
		return packageURL{}, false
	}
	kind, target, ok := strings.Cut(strings.TrimPrefix(raw, packageURLPrefix), packageURLSlash)
	if !ok {
		return packageURL{}, false
	}
	name, encoded, ok := strings.Cut(target, packageURLAt)
	if !ok || encoded == "" {
		return packageURL{}, false
	}
	version, err := url.PathUnescape(encoded)
	if err != nil || packageURLVersionEncoding.Replace(version) != encoded {
		return packageURL{}, false
	}
	switch kind {
	case packageURLNPM:
		group, leaf, scoped := strings.Cut(name, packageURLSlash)
		full := leaf
		if scoped {
			if !strings.HasPrefix(group, packageURLAtEncoded) {
				return packageURL{}, false
			}
			group = packageURLAt + strings.TrimPrefix(group, packageURLAtEncoded)
			full = group + packageURLSlash + leaf
		} else {
			group, leaf, full = "", name, name
		}
		if !yarnPackageName(full) {
			return packageURL{}, false
		}
		if _, ok := semver.Parse(version); !ok {
			return packageURL{}, false
		}
		return packageURL{ecosystem: NPM, group: group, name: leaf, version: version}, true
	case packageURLPyPI:
		normalized, ok := PyPIName(name)
		if !ok || normalized != name {
			return packageURL{}, false
		}
		if _, ok := PyPIVersion(version); !ok || strings.TrimSpace(version) != version {
			return packageURL{}, false
		}
		return packageURL{ecosystem: PyPI, name: name, version: version}, true
	default:
		return packageURL{}, false
	}
}

func (p packageURL) match(group, name, version string) (string, string, bool) {
	if p.group != group {
		return "", "", false
	}
	switch p.ecosystem {
	case NPM:
		if p.name != name || p.version != version {
			return "", "", false
		}
		if group != "" {
			name = group + packageURLSlash + name
		}
		return name, version, true
	case PyPI:
		name, ok := PyPIName(name)
		if !ok || p.name != name {
			return "", "", false
		}
		actual, ok := PyPIVersion(version)
		expected, _ := PyPIVersion(p.version)
		return name, actual, ok && actual == expected
	default:
		return "", "", false
	}
}

func inventoryText(raw jsontext.Value) (string, bool) {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.ReadToken()
	if err != nil || token.Kind() != jsontext.KindString {
		return "", false
	}
	return token.String(), true
}
