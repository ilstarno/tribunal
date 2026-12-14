// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"path"
	"regexp"
	"strings"
)

const (
	yarnModernNPMProtocol         = "npm:"
	yarnModernWorkspaceProtocol   = "workspace:"
	yarnModernDescriptorSeparator = ", "
	yarnModernParent              = ".."
	yarnModernParentPrefix        = "../"
	yarnModernRoot                = "."
	yarnModernWorkspaceStar       = "*"
	yarnModernWorkspaceTilde      = "~"
	yarnModernWorkspaceCaret      = "^"
)

var (
	yarnModernCacheKeyShape = regexp.MustCompile(`^[0-9]{1,10}(?:c[0-9])?$`)
	yarnModernChecksum      = regexp.MustCompile(`^(?:[0-9]{1,10}(?:c[0-9])?/)?[0-9a-f]{128}$`)
	yarnModernPathShape     = regexp.MustCompile(`^[a-zA-Z0-9_./-]+$`)
)

func yarnModernSplitLocator(value string) (string, string, bool) {
	if len(value) < 2 {
		return "", "", false
	}
	i := strings.IndexByte(value[1:], yarnPackageSeparator) + 1
	if i < 1 || !yarnPackageName(value[:i]) || len(value) == i+1 {
		return "", "", false
	}
	return value[:i], value[i+1:], true
}

func yarnModernDescriptor(token, name string, workspace bool) bool {
	actual, ref, ok := yarnModernSplitLocator(token)
	if !ok || actual != name {
		return false
	}
	if constraint, ok := strings.CutPrefix(ref, yarnModernNPMProtocol); ok {
		return yarnModernRegistryConstraint(constraint)
	}
	if constraint, ok := strings.CutPrefix(ref, yarnModernWorkspaceProtocol); ok && workspace {
		return yarnModernWorkspaceRange(constraint)
	}
	return false
}

func yarnModernRegistryConstraint(value string) bool {
	return strings.TrimSpace(value) == value && yarnConstraint.MatchString(value)
}

func yarnModernWorkspaceRange(value string) bool {
	if value == yarnModernParent {
		return false
	}
	switch value {
	case yarnModernWorkspaceStar, yarnModernWorkspaceCaret, yarnModernWorkspaceTilde:
		return true
	}
	return yarnModernWorkspacePath(value) || yarnModernRegistryConstraint(value)
}

func yarnModernWorkspacePath(value string) bool {
	return value == yarnModernRoot ||
		yarnModernPathShape.MatchString(value) && !path.IsAbs(value) && value != yarnModernParent &&
			!strings.HasPrefix(value, yarnModernParentPrefix) && path.Clean(value) == value
}
