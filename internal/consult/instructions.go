// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

const (
	findingInstructions = "Review this source-level finding. Explain what is known, what remains uncertain, the smallest defensive change, and a regression check. Return one review-proposal JSON record with the supplied version and case. Use likely-issue, needs-context, or not-an-issue. Use plain text fields, not commands or tool calls. Do not send a patch or mark the finding fixed."
	sqlInstructions     = "Explain the supplied generic SQL grammar observation only. Recovery may mean unsupported dialect or malformed syntax. Choose one of allowed_assessments. Return one sql-review-proposal JSON frame with the same version and case, assessment, and explanation. Do not infer database execution, source content, or a security verdict. Do not send commands, patches, or tool calls."
	logicInstructions   = "Review the supplied workflow observation matrix. Explain priorities for reviewing observed contradictions and gaps in the provided evidence. Return one logic-review-proposal frame with the same version and case, a unique ordered list of priorities selected from allowed_priorities (including every member of required_priorities), and a plain-text explanation. The traces are caller declarations, not authenticated facts or one shared execution. Do not infer source, identities, effective behavior or a release verdict. Do not send commands, patches, or tool calls."
)
