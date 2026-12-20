// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"slices"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	gitLabIssueDescription = "Unverified Tribunal review candidate"
	gitLabInformational    = "info"
)

type gitLabCodeQualityIssue struct {
	Description string         `json:"description"`
	CheckName   string         `json:"check_name"`
	Fingerprint casefile.ID    `json:"fingerprint"`
	Severity    string         `json:"severity"`
	Location    gitLabLocation `json:"location"`
}

type gitLabLocation struct {
	Path  string      `json:"path"`
	Lines gitLabLines `json:"lines"`
}

type gitLabLines struct {
	Begin uint32 `json:"begin"`
}

func GitLabCodeQuality(out io.Writer, entry event.Checkpoint) error {
	if err := validateCheckpoint(entry); err != nil {
		return err
	}
	issues, err := makeGitLabCodeQualityIssues(entry.Findings)
	if err != nil {
		return err
	}
	if err := json.MarshalWrite(reportWriter{out}, issues); err != nil {
		return fmt.Errorf("write GitLab Code Quality report: %w", err)
	}
	return nil
}

func makeGitLabCodeQualityIssues(findings []event.Finding) ([]gitLabCodeQualityIssue, error) {
	ordered := slices.Clone(findings)
	slices.SortFunc(ordered, event.CompareFindings)
	issues := make([]gitLabCodeQualityIssue, 0, len(ordered))
	for i, finding := range ordered {
		if i > 0 && event.CompareFindings(ordered[i-1], finding) == 0 {
			continue
		}
		candidate, err := casefile.New(finding.Rule, finding.Path, finding.Line)
		if err != nil {
			return nil, err
		}
		issues = append(issues, gitLabCodeQualityIssue{
			Description: gitLabIssueDescription,
			CheckName:   candidate.Rule,
			Fingerprint: candidate.ID,
			Severity:    gitLabInformational,
			Location:    gitLabLocation{Path: candidate.Path, Lines: gitLabLines{Begin: candidate.Line}},
		})
	}
	return issues, nil
}
