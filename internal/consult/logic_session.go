// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"io"
	"uuid"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

var errLogicInput = errors.New("invalid workflow consultation input")

func RunLogic(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reader := bufio.NewReaderSize(in, maxLineBytes)
	input, err := readFrame[logicInput](reader, maxLogicInputFrame)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil || input.Version != version || input.Kind != logicInputFrame || input.Bundle.Kind() != jsontext.KindBeginObject {
		return errLogicInput
	}
	observation, err := workflowlogic.InspectBundle(ctx, bytes.NewReader(input.Bundle))
	if err != nil {
		return err
	}
	request := logicRequest{
		Version: version, Kind: logicRequestFrame, Case: uuid.NewV7(), Observation: observation,
		Allowed: observation.Priorities(), Required: observation.Contradictions(),
		ResponseKind: logicProposalFrame, MaxExplanationBytes: maxTextBytes, Instructions: logicInstructions,
	}
	if err := writeFrame(out, request); err != nil {
		return err
	}
	proposal, err := readFrame[logicProposal](reader, maxLineBytes)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil || !proposal.valid(request) {
		return ErrResponse
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return writeFrame(out, logicRecord{Version: version, Kind: logicRecordFrame, Case: request.Case, Status: pendingReview, Observation: observation, Proposal: proposal})
}
