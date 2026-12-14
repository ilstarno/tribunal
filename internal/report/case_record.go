// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

type caseRecord struct {
	Case      casefile.Case   `json:"case"`
	Reference event.Reference `json:"reference"`
}

func Cases(out io.Writer, entry event.Checkpoint) error {
	cases := make([]caseRecord, 0, len(entry.Findings))
	for _, finding := range entry.Findings {
		item, err := casefile.New(finding.Rule, finding.Path, finding.Line)
		if err != nil {
			return err
		}
		cases = append(cases, caseRecord{Case: item, Reference: finding.Reference})
	}
	body, err := json.Marshal(caseReport{Version: schema, Review: entry.Review.String(), Verdict: verdict, Cases: cases})
	if err != nil {
		return err
	}
	_, err = out.Write(append(body, newline))
	return err
}
