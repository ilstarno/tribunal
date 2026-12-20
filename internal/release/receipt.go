// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import "time"

type Receipt struct {
	Subject        Subject
	PolicyRevision string
	Check          Check
	ObservedAt     time.Time
	State          EvidenceState
}
