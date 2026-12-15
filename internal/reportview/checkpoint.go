// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"errors"

	"github.com/ilstarno/tribunal/internal/event"
)

var errReportCheckpoint = errors.New("report requires a bounded terminal checkpoint")

func validateCheckpoint(entry event.Checkpoint) error {
	if entry.Stage != event.Record || entry.Findings == nil || len(entry.Findings) > event.MaxFindings {
		return errReportCheckpoint
	}
	return nil
}
