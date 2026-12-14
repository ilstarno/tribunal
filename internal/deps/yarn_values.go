// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/json/v2"
	"net/url"
	"strings"
)

const (
	yarnPackageSeparator = '@'
	yarnHTTPS            = "https"
	yarnTarballDirectory = "/-/"
	yarnTarballSuffix    = ".tgz"
	yarnFragmentLength   = 40
	yarnQuote            = '"'
	yarnEscape           = '\\'
)

func yarnSelector(token string) (string, bool) {
	i := strings.IndexByte(token[1:], yarnPackageSeparator) + 1
	if i < 1 || !yarnPackageName(token[:i]) || !yarnConstraint.MatchString(token[i+1:]) {
		return "", false
	}
	return token[:i], true
}

func yarnToken(line string) (string, string, bool) {
	line = strings.TrimLeft(line, " ")
	if line == "" {
		return "", "", false
	}
	if line[0] != yarnQuote {
		i := strings.IndexAny(line, " ,")
		if i < 0 {
			i = len(line)
		}
		token := line[:i]
		return token, strings.TrimLeft(line[i:], " "), yarnTokenText(token)
	}
	for i := 1; i < len(line); i++ {
		if line[i] == yarnEscape {
			i++
			continue
		}
		if line[i] != yarnQuote {
			continue
		}
		var token string
		if err := json.Unmarshal([]byte(line[:i+1]), &token); err != nil || !yarnTokenText(token) {
			return "", "", false
		}
		if next := i + 1; next < len(line) && line[next] != ' ' && line[next] != ',' {
			return "", "", false
		}
		return token, strings.TrimLeft(line[i+1:], " "), true
	}
	return "", "", false
}

func yarnTokenText(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < ' ' || r > '~' || r == yarnQuote || r == yarnEscape {
			return false
		}
	}
	return true
}

func yarnRegistryTarball(value, name, version string) bool {
	uri, err := url.Parse(value)
	if err != nil || uri.Scheme != yarnHTTPS || uri.Opaque != "" || uri.User != nil ||
		uri.RawQuery != "" || uri.ForceQuery || uri.Host != yarnRegistry && uri.Host != npmRegistry {
		return false
	}
	tarName := name
	if _, base, scoped := strings.Cut(name, "/"); scoped {
		tarName = base
	}
	expectedPath := "/" + name + yarnTarballDirectory + tarName + "-" + version + yarnTarballSuffix
	if uri.Path != expectedPath || uri.EscapedPath() != expectedPath {
		return false
	}
	return uri.Fragment == "" || len(uri.Fragment) == yarnFragmentLength && yarnHex(uri.Fragment)
}

func yarnHex(value string) bool {
	for _, c := range value {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}
