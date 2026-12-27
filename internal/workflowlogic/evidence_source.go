// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type evidenceSource string

const (
	evidenceKind   evidenceSource = "supplied-trace"
	bundleEvidence evidenceSource = "caller-supplied-traces"
)
