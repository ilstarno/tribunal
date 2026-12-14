// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"regexp"
	"strings"
)

const (
	pyPIIdentityMaxBytes = 256
	pyPIZero             = "0"
	pyPISeparator        = "."
	pyPIEpoch            = "!"
	pyPILocal            = "+"
	pyPIPreAlpha         = "a"
	pyPIPreBeta          = "b"
	pyPIPreCandidate     = "rc"
	pyPIPost             = "post"
	pyPIDev              = "dev"
	pyPIHyphen           = "-"
)

var (
	pyPINamePattern     = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?$`)
	pyPINameSeparators  = regexp.MustCompile(`[-_.]+`)
	pyPIVersionPattern  = regexp.MustCompile(`(?i)^v?(?:(?P<epoch>[0-9]+)!)?(?P<release>[0-9]+(?:\.[0-9]+)*)(?:[-_.]?(?P<pre>alpha|beta|preview|pre|rc|a|b|c)[-_.]?(?P<pre_num>[0-9]+)?)?(?:-(?P<post_implicit>[0-9]+)|[-_.]?(?P<post>post|rev|r)[-_.]?(?P<post_num>[0-9]+)?)?(?:[-_.]?(?P<dev>dev)[-_.]?(?P<dev_num>[0-9]+)?)?(?:\+(?P<local>[a-z0-9]+(?:[-_.][a-z0-9]+)*))?$`)
	pyPILocalSeparators = strings.NewReplacer("-", pyPISeparator, "_", pyPISeparator)
)

const (
	pyPIGroupEpoch        = 1
	pyPIGroupRelease      = 2
	pyPIGroupPre          = 3
	pyPIGroupPreNumber    = 4
	pyPIGroupPostImplicit = 5
	pyPIGroupPost         = 6
	pyPIGroupPostNumber   = 7
	pyPIGroupDev          = 8
	pyPIGroupDevNumber    = 9
	pyPIGroupLocal        = 10
)

func PyPIName(value string) (string, bool) {
	if len(value) > pyPIIdentityMaxBytes || !asciiPyPI(value) || !pyPINamePattern.MatchString(value) {
		return "", false
	}
	return pyPINameSeparators.ReplaceAllString(strings.ToLower(value), pyPIHyphen), true
}

// PyPIVersion compares identities, not requirement specifiers
func PyPIVersion(value string) (string, bool) {
	if len(value) > pyPIIdentityMaxBytes || !asciiPyPI(value) {
		return "", false
	}
	match := pyPIVersionPattern.FindStringSubmatch(strings.ToLower(strings.TrimSpace(value)))
	if len(match) == 0 {
		return "", false
	}
	var key strings.Builder
	if epoch := pyPIDecimal(match[pyPIGroupEpoch]); epoch != pyPIZero {
		key.WriteString(epoch)
		key.WriteString(pyPIEpoch)
	}
	key.WriteString(pyPIReleaseKey(match[pyPIGroupRelease]))
	if pre := match[pyPIGroupPre]; pre != "" {
		key.WriteString(pyPIPreKey(pre))
		key.WriteString(pyPIDecimal(match[pyPIGroupPreNumber]))
	}
	if post := match[pyPIGroupPostImplicit]; post != "" {
		writePyPISuffix(&key, pyPIPost, post)
	} else if match[pyPIGroupPost] != "" {
		writePyPISuffix(&key, pyPIPost, match[pyPIGroupPostNumber])
	}
	if match[pyPIGroupDev] != "" {
		writePyPISuffix(&key, pyPIDev, match[pyPIGroupDevNumber])
	}
	if local := match[pyPIGroupLocal]; local != "" {
		key.WriteString(pyPILocal)
		key.WriteString(pyPILocalKey(local))
	}
	return key.String(), true
}

func pyPIReleaseKey(value string) string {
	parts := strings.Split(value, pyPISeparator)
	for i, part := range parts {
		parts[i] = pyPIDecimal(part)
	}
	for len(parts) > 1 && parts[len(parts)-1] == pyPIZero {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, pyPISeparator)
}

func writePyPISuffix(key *strings.Builder, name, serial string) {
	key.WriteString(pyPISeparator)
	key.WriteString(name)
	key.WriteString(pyPIDecimal(serial))
}

func pyPIPreKey(value string) string {
	switch value {
	case "a", "alpha":
		return pyPIPreAlpha
	case "b", "beta":
		return pyPIPreBeta
	default:
		return pyPIPreCandidate
	}
}

func pyPILocalKey(value string) string {
	parts := strings.Split(pyPILocalSeparators.Replace(value), pyPISeparator)
	for i, part := range parts {
		if strings.IndexFunc(part, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
			parts[i] = pyPIDecimal(part)
		}
	}
	return strings.Join(parts, pyPISeparator)
}

func pyPIDecimal(value string) string {
	if digits := strings.TrimLeft(value, pyPIZero); digits != "" {
		return digits
	}
	return pyPIZero
}

func asciiPyPI(value string) bool {
	for i := range len(value) {
		if value[i] > 0x7f {
			return false
		}
	}
	return true
}
