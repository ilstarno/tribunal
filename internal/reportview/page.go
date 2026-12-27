// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"fmt"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	presentLabel     = "File present"
	unavailableLabel = "File unavailable"
	uncheckedLabel   = "File not checked"
)

type page struct {
	Review  string
	Rows    []row
	Summary referenceSummary
}

func makePage(entry event.Checkpoint) (page, error) {
	if err := validateCheckpoint(entry); err != nil {
		return page{}, err
	}
	rows := make([]row, 0, len(entry.Findings))
	for index, finding := range entry.Findings {
		c, err := casefile.New(finding.Rule, finding.Path, finding.Line)
		if err != nil {
			return page{}, fmt.Errorf("report finding %d: %w", index+1, err)
		}
		rows = append(rows, row{
			Case: c.ID, Rule: c.Rule, Path: c.Path, Line: c.Line,
			Reference: referenceLabel(finding.Reference),
		})
	}
	return page{Review: entry.Review.String(), Rows: rows, Summary: summarizeReferences(entry.Findings)}, nil
}

func referenceLabel(reference event.Reference) string {
	switch reference {
	case event.Present:
		return presentLabel
	case event.Unavailable:
		return unavailableLabel
	default:
		return uncheckedLabel
	}
}
