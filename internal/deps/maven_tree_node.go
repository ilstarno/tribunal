// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"regexp"
	"strings"
)

const (
	mavenTreeMaxToken  = 256
	mavenTreeSeparator = ":"
	mavenTreeGroup     = "groupId"
	mavenTreeArtifact  = "artifactId"
	mavenTreeVersion   = "version"
	mavenTreeType      = "type"
	mavenTreeScope     = "scope"
	mavenTreeClass     = "classifier"
	mavenTreeOptional  = "optional"
	mavenTreeTrue      = "true"
	mavenTreeFalse     = "false"
	mavenTreeJar       = "jar"
	mavenTreeCompile   = "compile"
	mavenTreeRuntime   = "runtime"
	mavenTreeProvided  = "provided"
	mavenTreeTest      = "test"
	mavenTreeSnapshot  = "-SNAPSHOT"
)

var (
	mavenTreeToken   = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,255}$`)
	mavenTreeRelease = regexp.MustCompile(`^[0-9][A-Za-z0-9_.-]{0,255}$`)
)

type mavenTreeNode struct {
	group      *string
	artifact   *string
	version    *string
	kind       *string
	scope      *string
	classifier *string
	optional   *string
}

func (n *mavenTreeNode) field(key string) **string {
	switch key {
	case mavenTreeGroup:
		return &n.group
	case mavenTreeArtifact:
		return &n.artifact
	case mavenTreeVersion:
		return &n.version
	case mavenTreeType:
		return &n.kind
	case mavenTreeScope:
		return &n.scope
	case mavenTreeClass:
		return &n.classifier
	case mavenTreeOptional:
		return &n.optional
	default:
		return nil
	}
}

func (n mavenTreeNode) identity(root bool) (string, string, error) {
	if n.group == nil || n.artifact == nil || n.version == nil || n.kind == nil ||
		n.scope == nil || n.classifier == nil || n.optional == nil {
		return "", "", ErrMavenTreeInvalid
	}
	if !mavenTreeToken.MatchString(*n.group) || !mavenTreeToken.MatchString(*n.artifact) ||
		!mavenTreeToken.MatchString(*n.kind) || *n.optional != mavenTreeTrue && *n.optional != mavenTreeFalse {
		return "", "", ErrMavenTreeInvalid
	}
	if len(*n.group)+len(mavenTreeSeparator)+len(*n.artifact) > mavenTreeMaxToken {
		return "", "", ErrMavenTreeLimit
	}
	if !mavenTreeRelease.MatchString(*n.version) {
		return "", "", ErrMavenTreeUnsupported
	}
	if root {
		if *n.scope != "" || *n.classifier != "" {
			return "", "", ErrMavenTreeUnsupported
		}
	} else if *n.kind != mavenTreeJar || *n.classifier != "" || !mavenTreeSupportedScope(*n.scope) ||
		strings.HasSuffix(strings.ToUpper(*n.version), mavenTreeSnapshot) {
		return "", "", ErrMavenTreeUnsupported
	}
	return *n.group + mavenTreeSeparator + *n.artifact, *n.version, nil
}

func mavenTreeSupportedScope(scope string) bool {
	switch scope {
	case mavenTreeCompile, mavenTreeRuntime, mavenTreeProvided, mavenTreeTest:
		return true
	default:
		return false
	}
}
