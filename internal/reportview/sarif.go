// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/url"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	sarifSchema        = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"
	sarifVersion       = "2.1.0"
	sarifToolName      = "Tribunal"
	sarifReview        = "review"
	sarifNoSeverity    = "none"
	sarifReviewMessage = "Unverified review candidate. Human review is required."
)

var errSARIFCheckpoint = errors.New("SARIF report requires a bounded terminal checkpoint")

func SARIF(out io.Writer, entry event.Checkpoint) error {
	if entry.Stage != event.Record || entry.Findings == nil || len(entry.Findings) > event.MaxFindings {
		return errSARIFCheckpoint
	}
	results := make([]sarifResult, 0, len(entry.Findings))
	for index, finding := range entry.Findings {
		result, err := makeSARIFResult(finding)
		if err != nil {
			return fmt.Errorf("SARIF report finding %d: %w", index+1, err)
		}
		results = append(results, result)
	}
	log := sarifLog{
		Schema:  sarifSchema,
		Version: sarifVersion,
		Runs: []sarifRun{{
			Tool:    sarifTool{Driver: sarifDriver{Name: sarifToolName}},
			Results: results,
		}},
	}
	if err := json.MarshalWrite(out, log); err != nil {
		return fmt.Errorf("write SARIF report: %w", err)
	}
	return nil
}

func makeSARIFResult(finding event.Finding) (sarifResult, error) {
	item, err := casefile.New(finding.Rule, finding.Path, finding.Line)
	if err != nil {
		return sarifResult{}, err
	}
	path := url.URL{Path: item.Path}
	return sarifResult{
		Rule:    item.Rule,
		Kind:    sarifReview,
		Level:   sarifNoSeverity,
		Message: sarifMessage{Text: sarifReviewMessage},
		Locations: []sarifLocation{{
			Physical: sarifPhysicalLocation{
				Artifact: sarifArtifactLocation{URI: path.EscapedPath()},
				Region:   sarifRegion{StartLine: item.Line},
			},
		}},
	}, nil
}
