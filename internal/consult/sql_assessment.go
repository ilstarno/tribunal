// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "slices"

const (
	checkSyntax     sqlAssessment = "check-syntax"
	checkDialect    sqlAssessment = "check-dialect"
	sqlNeedsContext sqlAssessment = "needs-context"
	noRecovery      sqlAssessment = "no-recovery-observed"
)

type sqlAssessment string

func allowedSQLAssessments(recovered bool) []sqlAssessment {
	if recovered {
		return []sqlAssessment{checkSyntax, checkDialect, sqlNeedsContext}
	}
	return []sqlAssessment{noRecovery, sqlNeedsContext}
}

func (a sqlAssessment) valid(recovered bool) bool {
	return slices.Contains(allowedSQLAssessments(recovered), a)
}
