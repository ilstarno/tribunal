// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
)

const (
	candidateBudgetDiagnostic = "tribunal: candidate budget exceeded: %d > %d\n"
	deltaBudgetDiagnostic     = "tribunal: current-only candidate budget exceeded: %d > %d\n"
)

func runCandidateGate(ctx context.Context, args []string, in io.Reader, diagnostic io.Writer, countCandidates func(context.Context, io.Reader) (int, error), exceeded string) int {
	if len(args) != commandAndValueArity {
		return showUsage(diagnostic)
	}
	budget, err := strconv.ParseUint(args[1], decimalBase, candidateBudgetBits)
	if err != nil {
		return showUsage(diagnostic)
	}
	count, err := countCandidates(ctx, in)
	if err != nil {
		fmt.Fprintln(diagnostic, "tribunal:", err)
		return failure
	}
	if uint64(count) > budget {
		fmt.Fprintf(diagnostic, exceeded, count, budget)
		return candidateBudgetExit
	}
	return success
}
