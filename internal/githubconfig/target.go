// Project: Tribunal contributors
// Author: Indrit Zeqiri

package githubconfig

import (
	"net/url"
	"strings"
)

const (
	apiHost        = "api.github.com"
	apiScheme      = "https"
	apiBaseURL     = apiScheme + "://" + apiHost + "/"
	repoPathPrefix = "/repos/"
	branchRulePath = "/rules/branches/"
	pathSeparator  = "/"
	maxOwnerBytes  = 39
	maxRepoBytes   = 100
	maxBranchBytes = 255
	refPrefix      = "refs/"
	dotPair        = ".."
	lockSuffix     = ".lock"
)

type target struct {
	owner  string
	repo   string
	branch string
}

func parseTarget(repository, branch string) (target, bool) {
	owner, repo, ok := strings.Cut(repository, pathSeparator)
	if !ok || !identifier(owner, maxOwnerBytes, false) || !identifier(repo, maxRepoBytes, true) ||
		!validBranch(branch) {
		return target{}, false
	}
	return target{owner: owner, repo: repo, branch: url.PathEscape(branch)}, true
}

func identifier(value string, maxBytes int, allowDecoration bool) bool {
	if len(value) == 0 || len(value) > maxBytes || value == "." || value == dotPair {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '-' || (allowDecoration && (r == '_' || r == '.')) {
			continue
		}
		return false
	}
	return true
}

func validBranch(branch string) bool {
	if len(branch) > maxBranchBytes || strings.HasPrefix(branch, refPrefix) ||
		strings.HasPrefix(branch, "-") || strings.HasSuffix(branch, ".") || strings.Contains(branch, dotPair) {
		return false
	}
	for part := range strings.SplitSeq(branch, pathSeparator) {
		if !identifier(part, maxBranchBytes, true) || strings.HasPrefix(part, ".") || strings.HasSuffix(part, lockSuffix) {
			return false
		}
	}
	return true
}

func (t target) requestPath() string {
	return repoPathPrefix + t.owner + pathSeparator + t.repo + branchRulePath + t.branch
}
