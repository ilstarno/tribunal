// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

type assessment string

const (
	likelyIssue  assessment = "likely-issue"
	needsContext assessment = "needs-context"
	notAnIssue   assessment = "not-an-issue"
)
