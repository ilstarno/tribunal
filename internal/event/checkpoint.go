// Project: Tribunal contributors
// Author: Indrit Zeqiri

package event

import "uuid"

const JournalVersion = 1

type Checkpoint struct {
	Version  int       `json:"version"`
	Review   uuid.UUID `json:"review"`
	Stage    Stage     `json:"stage"`
	Findings []Finding `json:"findings"`
}
