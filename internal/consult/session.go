// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"context"
	"io"
	"strings"
	"unicode"
	"uuid"

	"github.com/ilstarno/tribunal/internal/platform"
)

func Run(ctx context.Context, finding Finding, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if finding.Line == 0 || !platform.ValidPath(finding.Path) || !platform.ValidRule(finding.Rule) {
		return ErrFinding
	}
	id := uuid.NewV7()
	question := request{Version: version, Kind: requestFrame, Case: id, Finding: finding, Instructions: instructions}
	if err := writeFrame(out, question); err != nil {
		return err
	}
	answer, err := readProposal(in, id)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return writeFrame(out, record{Version: version, Kind: recordFrame, Case: id, Status: pendingReview, Finding: finding, Proposal: answer})
}

func readProposal(in io.Reader, id uuid.UUID) (response, error) {
	reader := bufio.NewReaderSize(in, maxLineBytes)
	proposal, err := readFrame[response](reader, maxLineBytes)
	if err != nil {
		return response{}, ErrResponse
	}
	if proposal.Version != version || proposal.Kind != responseFrame || proposal.Case != id {
		return response{}, ErrResponse
	}
	switch proposal.Assessment {
	case likelyIssue, needsContext, notAnIssue:
	default:
		return response{}, ErrResponse
	}
	if !validText(proposal.Explanation, true) || !validText(proposal.ProposedChange, proposal.Assessment == likelyIssue) ||
		!validText(proposal.RegressionCheck, proposal.Assessment == likelyIssue) {
		return response{}, ErrResponse
	}
	return proposal, nil
}

func validText(text string, required bool) bool {
	return len(text) <= maxTextBytes && (!required || strings.TrimSpace(text) != "") &&
		!strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}
