// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"regexp"
	"strings"

	"github.com/ilstarno/tribunal/internal/deps/semver"
)

const (
	pnpmSHA1            = "sha1"
	pnpmSHA256          = "sha256"
	pnpmSHA384          = "sha384"
	pnpmSHA512          = "sha512"
	pnpmDigestSeparator = "-"
	pnpmPeerDelimiters  = "()"
	pnpmRelativeParent  = "../"
	pnpmNameMaxBytes    = 214
	pnpmIdentitySep     = "@"
	pnpmPeerOpen        = '('
	pnpmPeerClose       = ')'
	pnpmMaxPeerDepth    = 16
)

var (
	pnpmNameShape       = regexp.MustCompile(`^(?:@[a-z0-9][a-z0-9._~-]*/)?[a-z0-9][a-z0-9._~-]*$`)
	pnpmConstraintShape = regexp.MustCompile(`^[A-Za-z0-9.*+^~<>=|_ -]+$`)
	pnpmPlatformShape   = regexp.MustCompile(`^!?[a-z0-9][a-z0-9_-]*$`)
	pnpmPathShape       = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)
)

func pnpmNameValid(value string) bool {
	return len(value) <= pnpmNameMaxBytes && pnpmNameShape.MatchString(value)
}

func pnpmConstraint(value string) bool { return pnpmConstraintShape.MatchString(value) }
func pnpmPlatform(value string) bool   { return pnpmPlatformShape.MatchString(value) }

func pnpmSafePath(value string) bool {
	return !strings.HasPrefix(value, pnpmRelativeParent) && pnpmPathShape.MatchString(value)
}

func pnpmPackageID(value string) (string, string, bool) {
	i := strings.LastIndex(value, pnpmIdentitySep)
	if i <= 0 {
		return "", "", false
	}
	name, version := value[:i], value[i+1:]
	_, exact := semver.Parse(version)
	return name, version, exact && pnpmNameValid(name)
}

func pnpmSnapshotID(value string) (string, bool) {
	base, rest := pnpmPeerIdentity(value)
	if _, _, ok := pnpmPackageID(base); !ok {
		return "", false
	}
	rest, ok := pnpmPeerTail(rest, 0)
	return base, ok && rest == ""
}

func pnpmPeerIdentity(value string) (string, string) {
	i := strings.IndexAny(value, pnpmPeerDelimiters)
	if i < 0 {
		return value, ""
	}
	return value[:i], value[i:]
}

func pnpmPeerTail(value string, depth int) (string, bool) {
	if depth >= pnpmMaxPeerDepth {
		return value, value == "" || value[0] == pnpmPeerClose
	}
	for len(value) > 0 && value[0] == pnpmPeerOpen {
		base, rest := pnpmPeerIdentity(value[1:])
		if _, _, ok := pnpmPackageID(base); !ok {
			return "", false
		}
		rest, ok := pnpmPeerTail(rest, depth+1)
		if !ok || len(rest) == 0 || rest[0] != pnpmPeerClose {
			return "", false
		}
		value = rest[1:]
	}
	return value, true
}

func pnpmIntegrity(value string) bool {
	name, encoded, ok := strings.Cut(value, pnpmDigestSeparator)
	if !ok {
		return false
	}
	var size int
	switch name {
	case pnpmSHA1:
		size = sha1.Size
	case pnpmSHA256:
		size = sha256.Size
	case pnpmSHA384:
		size = sha512.Size384
	case pnpmSHA512:
		size = sha512.Size
	default:
		return false
	}
	if len(encoded) != base64.StdEncoding.EncodedLen(size) {
		return false
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(encoded)
	return err == nil && len(decoded) == size
}
