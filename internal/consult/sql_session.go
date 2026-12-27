// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"uuid"

	"github.com/ilstarno/tribunal/internal/document"
	"github.com/ilstarno/tribunal/internal/sqlsyntax"
)

var errSQLInput = errors.New("invalid SQL consultation input")

func RunSQL(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reader := bufio.NewReaderSize(in, maxLineBytes)
	input, err := readFrame[sqlInput](reader, maxSQLInputFrame)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil || input.Version != version || input.Kind != sqlInputFrame || input.Source == nil {
		return errSQLInput
	}
	if len(*input.Source) > document.MaxBytes || strings.TrimSpace(*input.Source) == "" {
		return errSQLInput
	}
	observation, err := sqlsyntax.Inspect(ctx, strings.NewReader(*input.Source))
	if err != nil {
		return err
	}
	id := uuid.NewV7()
	request := sqlRequest{
		Version: version, Kind: sqlRequestFrame, Case: id, Observation: observation,
		Allowed: allowedSQLAssessments(observation.Recovered()), ResponseKind: sqlResponseFrame,
		MaxExplanationBytes: maxTextBytes, Instructions: sqlInstructions,
	}
	if err := writeFrame(out, request); err != nil {
		return err
	}
	proposal, err := readFrame[sqlResponse](reader, maxLineBytes)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil || proposal.Version != version || proposal.Kind != sqlResponseFrame || proposal.Case != id {
		return ErrResponse
	}
	if !proposal.Assessment.valid(observation.Recovered()) || !validText(proposal.Explanation, true) {
		return ErrResponse
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return writeFrame(out, sqlRecord{Version: version, Kind: sqlRecordFrame, Case: id, Status: pendingReview, Observation: observation, Proposal: proposal})
}
