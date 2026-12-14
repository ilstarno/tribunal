// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

const (
	version      = 1
	maxLineBytes = 16 << 10
	maxTextBytes = 2048
	delimiter    = '\n'
	instructions = "Review this source-level finding. Explain what is known, what remains uncertain, the smallest defensive change, and a regression check. Return one review-proposal JSON record with the supplied version and case. Use likely-issue, needs-context, or not-an-issue. Use plain text fields, not commands or tool calls. Do not send a patch or mark the finding fixed."
)
