// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

type EvidenceState uint8

const (
	EvidenceUnknown EvidenceState = iota
	EvidenceSatisfied
	EvidenceDefect
)
