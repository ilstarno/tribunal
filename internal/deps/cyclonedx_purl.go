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
	cyclonePURLMaxBytes = 1024
	cyclonePURLPrefix   = "pkg:"
	cycloneSlash        = "/"
	cycloneAt           = "@"
	cycloneAtEncoded    = "%40"
	cycloneNPM          = "npm"
	cyclonePyPI         = "pypi"
	cycloneURLSuffixes  = "?#"
)

var (
	cycloneVersionEncoding = strings.NewReplacer("+", "%2B", "!", "%21")
)

type cyclonePURL struct {
	ecosystem Ecosystem
	group     string
	name      string
	version   string
}

func parseCyclonePURL(raw string) (cyclonePURL, bool) {
	if len(raw) > cyclonePURLMaxBytes || !strings.HasPrefix(raw, cyclonePURLPrefix) || strings.ContainsAny(raw, cycloneURLSuffixes) {
		return cyclonePURL{}, false
	}
	kind, target, ok := strings.Cut(strings.TrimPrefix(raw, cyclonePURLPrefix), cycloneSlash)
	if !ok {
		return cyclonePURL{}, false
	}
	name, encoded, ok := strings.Cut(target, cycloneAt)
	if !ok || encoded == "" {
		return cyclonePURL{}, false
	}
	version, err := url.PathUnescape(encoded)
	if err != nil || cycloneVersionEncoding.Replace(version) != encoded {
		return cyclonePURL{}, false
	}
	switch kind {
	case cycloneNPM:
		group, leaf, scoped := strings.Cut(name, cycloneSlash)
		full := leaf
		if scoped {
			if !strings.HasPrefix(group, cycloneAtEncoded) {
				return cyclonePURL{}, false
			}
			group = cycloneAt + strings.TrimPrefix(group, cycloneAtEncoded)
			full = group + cycloneSlash + leaf
		} else {
			group, leaf, full = "", name, name
		}
		if !yarnPackageName(full) {
			return cyclonePURL{}, false
		}
		if _, ok := semver.Parse(version); !ok {
			return cyclonePURL{}, false
		}
		return cyclonePURL{ecosystem: NPM, group: group, name: leaf, version: version}, true
	case cyclonePyPI:
		normalized, ok := PyPIName(name)
		if !ok || normalized != name {
			return cyclonePURL{}, false
		}
		if _, ok := PyPIVersion(version); !ok || strings.TrimSpace(version) != version {
			return cyclonePURL{}, false
		}
		return cyclonePURL{ecosystem: PyPI, name: name, version: version}, true
	default:
		return cyclonePURL{}, false
	}
}

func (p cyclonePURL) match(group, name, version string) (string, string, bool) {
	if p.group != group {
		return "", "", false
	}
	switch p.ecosystem {
	case NPM:
		if p.name != name || p.version != version {
			return "", "", false
		}
		if group != "" {
			name = group + cycloneSlash + name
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

func cycloneText(raw jsontext.Value) (string, bool) {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.ReadToken()
	if err != nil || token.Kind() != jsontext.KindString {
		return "", false
	}
	return token.String(), true
}
