// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	sonarEngine             = "tribunal"
	sonarCandidate          = "Unverified review candidate"
	sonarRuleDescription    = "Tribunal recorded a review candidate. Human review is required."
	sonarCleanCodeAttribute = "CONVENTIONAL"
	sonarCodeSmell          = "CODE_SMELL"
	sonarInformational      = "INFO"
	sonarMaintainability    = "MAINTAINABILITY"
	sonarMaximumLine        = math.MaxInt32
)

var errSonarCoordinate = errors.New("finding coordinate is outside the SonarQube export format")

func Sonar(out io.Writer, entry event.Checkpoint) error {
	if err := validateCheckpoint(entry); err != nil {
		return err
	}
	log, err := makeSonarReport(entry.Findings)
	if err != nil {
		return err
	}
	if err := json.MarshalWrite(reportWriter{out}, log); err != nil {
		return fmt.Errorf("write SonarQube report: %w", err)
	}
	return nil
}

func makeSonarReport(findings []event.Finding) (sonarReport, error) {
	ordered := slices.Clone(findings)
	slices.SortFunc(ordered, event.CompareFindings)
	ids := make(map[string]struct{})
	issues := make([]sonarIssue, 0, len(ordered))
	for index, finding := range ordered {
		if !platform.ValidRule(finding.Rule) || !platform.ValidCoordinatePath(finding.Path) ||
			finding.Line == 0 || finding.Line > sonarMaximumLine {
			return sonarReport{}, errSonarCoordinate
		}
		if index > 0 && event.CompareFindings(ordered[index-1], finding) == 0 {
			continue
		}
		issues = append(issues, sonarIssue{
			Rule: finding.Rule,
			PrimaryLocation: sonarLocation{
				Message:   sonarCandidate,
				FilePath:  finding.Path,
				TextRange: sonarTextRange{StartLine: finding.Line},
			},
		})
		ids[finding.Rule] = struct{}{}
	}
	ruleIDs := make([]string, 0, len(ids))
	for id := range ids {
		ruleIDs = append(ruleIDs, id)
	}
	slices.Sort(ruleIDs)
	rules := make([]sonarRule, 0, len(ruleIDs))
	for _, id := range ruleIDs {
		rules = append(rules, sonarRule{
			ID: id, Name: sonarCandidate, Description: sonarRuleDescription, Engine: sonarEngine,
			CleanCodeAttribute: sonarCleanCodeAttribute, Type: sonarCodeSmell, Severity: sonarInformational,
			Impacts: []sonarImpact{{SoftwareQuality: sonarMaintainability, Severity: sonarInformational}},
		})
	}
	return sonarReport{Rules: rules, Issues: issues}, nil
}
