// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/usecase"
)

const (
	ciJUnit            = "junit"
	ciTAP              = "tap"
	ciReplayDiagnostic = "review report: %v\n"
)

func runCIReplay(ctx context.Context, args []string, in io.Reader, out, diagnostic io.Writer) int {
	if len(args) != commandAndTwoValuesArity {
		return showUsage(diagnostic)
	}
	var write func(io.Writer, report.CandidateAssertion) error
	switch args[1] {
	case ciJUnit:
		write = report.WriteJUnit
	case ciTAP:
		write = report.WriteTAP
	default:
		return showUsage(diagnostic)
	}
	budget, err := strconv.ParseUint(args[2], decimalBase, candidateBudgetBits)
	if err != nil {
		return showUsage(diagnostic)
	}
	count, err := usecase.ReviewCandidateCount(ctx, in)
	if err == nil {
		err = write(out, report.CandidateAssertion{Count: count, Budget: budget})
	}
	if err != nil {
		fmt.Fprintf(diagnostic, ciReplayDiagnostic, err)
		return failure
	}
	return success
}
