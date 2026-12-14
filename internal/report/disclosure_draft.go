// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	disclosureVersion = 1
	disclosureStatus  = "needs-human-review"
	disclosureUnknown = "not-established"
)

var ErrCaseNotFound = errors.New("case is not in the review journal")

type disclosureDraft struct {
	Version   int                `json:"version"`
	Case      casefile.Case      `json:"case"`
	Reference event.Reference    `json:"reference"`
	Verdict   string             `json:"verdict"`
	Status    string             `json:"status"`
	Unknowns  disclosureUnknowns `json:"unknowns"`
}

type disclosureUnknowns struct {
	Product    string `json:"affected_product"`
	Versions   string `json:"affected_versions"`
	Impact     string `json:"impact"`
	Remedy     string `json:"remediation"`
	Disclosure string `json:"disclosure_status"`
}

func DisclosureDraft(out io.Writer, entry event.Checkpoint, id casefile.ID) error {
	for _, finding := range entry.Findings {
		item, err := casefile.New(finding.Rule, finding.Path, finding.Line)
		if err != nil {
			return err
		}
		if item.ID == id {
			return writeDisclosureDraft(out, item, finding.Reference)
		}
	}
	return ErrCaseNotFound
}

func writeDisclosureDraft(out io.Writer, item casefile.Case, reference event.Reference) error {
	body, err := json.Marshal(disclosureDraft{
		Version: disclosureVersion, Case: item, Reference: reference,
		Verdict: verdict, Status: disclosureStatus,
		Unknowns: disclosureUnknowns{
			Product: disclosureUnknown, Versions: disclosureUnknown, Impact: disclosureUnknown,
			Remedy: disclosureUnknown, Disclosure: disclosureUnknown,
		},
	})
	if err != nil {
		return fmt.Errorf("encode disclosure draft: %w", err)
	}
	body = append(body, newline)
	n, err := out.Write(body)
	if err == nil && n != len(body) {
		return io.ErrShortWrite
	}
	return err
}
