// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"context"
	"io"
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
	question := request{Version: version, Kind: findingRequestFrame, Case: id, Finding: finding, Instructions: findingInstructions}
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
	return writeFrame(out, record{Version: version, Kind: findingRecordFrame, Case: id, Status: pendingReview, Finding: finding, Proposal: answer})
}

func readProposal(in io.Reader, id uuid.UUID) (response, error) {
	reader := bufio.NewReaderSize(in, maxLineBytes)
	proposal, err := readFrame[response](reader, maxLineBytes)
	if err != nil {
		return response{}, ErrResponse
	}
	if proposal.Version != version || proposal.Kind != findingResponseFrame || proposal.Case != id {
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
