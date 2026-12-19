// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"io"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/reviewmeta"
)

func CaseEvidence(out io.Writer, entry event.Checkpoint, id casefile.ID) error {
	item, reference, err := selectCase(entry, id)
	if err != nil {
		return err
	}
	return reviewmeta.WriteCase(out, item, entry, reference, verdict)
}

func selectCase(entry event.Checkpoint, id casefile.ID) (casefile.Case, event.Reference, error) {
	for _, finding := range entry.Findings {
		item, err := casefile.New(finding.Rule, finding.Path, finding.Line)
		if err != nil {
			return casefile.Case{}, event.Unchecked, err
		}
		if item.ID == id {
			return item, finding.Reference, nil
		}
	}
	return casefile.Case{}, event.Unchecked, ErrCaseNotFound
}
