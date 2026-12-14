// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/ilstarno/tribunal/internal/consult"
	"github.com/ilstarno/tribunal/internal/ingest"
	"github.com/ilstarno/tribunal/internal/operator"
	"github.com/ilstarno/tribunal/internal/proof"
	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/reportview"
	"github.com/ilstarno/tribunal/internal/scan"
	"github.com/ilstarno/tribunal/internal/usecase"
)

type command string

const scanGo command = "scan-go"
const scanArguments = 2
const scanCheckout command = "scan"
const consultFinding command = "consult"
const consultArguments = 4
const decimalBase = 10
const lineBits = 32
const sarifIntake command = "ingest-sarif"
const provePolicy command = "prove-policy"
const mismatchExit = 3
const doctor command = "doctor"
const guide command = "operator-guide"
const setup command = "setup"
const installAgents = "--install-agents"
const setupArguments = 3
const setupClientArguments = 4
const reviewCheckout command = "review"
const scanScope command = "scan-scope"
const scanFiles command = "scan-files"
const discover command = "capabilities"
const dependencyAdvisories command = "advisories"
const exportCases command = "cases"
const exportHTML command = "replay-html"

const (
	verify          command = "verify"
	replay          command = "replay"
	success                 = 0
	failure                 = 1
	usage                   = 2
	verifyArguments         = 3
	replayArguments         = 1
	usageText               = "usage: tribunal scan-scope CHECKOUT | tribunal scan-files CHECKOUT < FILES.json | tribunal advisories (go|npm) MANIFEST < OSV.json | tribunal review CHECKOUT JOURNAL | tribunal capabilities | tribunal doctor CHECKOUT | tribunal operator-guide | tribunal setup --install-agents CHECKOUT [claude] | tribunal prove-policy < MODEL | tribunal consult RULE PATH LINE | tribunal verify CHECKOUT JOURNAL < findings.json | tribunal replay < JOURNAL | tribunal cases < JOURNAL | tribunal replay-html < JOURNAL | tribunal ingest-sarif < SARIF | tribunal scan CHECKOUT | tribunal scan-go RELATIVE_PATH < SOURCE.go"
)

func Run(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	if len(args) == 0 {
		return showUsage(stderr)
	}
	var err error
	switch command(args[0]) {
	case dependencyAdvisories:
		if len(args) != verifyArguments || (args[1] != usecase.ManifestGo && args[1] != usecase.ManifestNPM) {
			return showUsage(stderr)
		}
		err = usecase.Advisories(ctx, args[1], args[2], in, out)
	case discover:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = capabilities(out)
	case consultFinding:
		if len(args) != consultArguments {
			return showUsage(stderr)
		}
		line, parseErr := strconv.ParseUint(args[3], decimalBase, lineBits)
		if parseErr != nil || line == 0 {
			return showUsage(stderr)
		}
		err = consult.Run(ctx, consult.Finding{Rule: args[1], Path: args[2], Line: uint32(line)}, in, out)
	case sarifIntake:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = ingest.SARIF(ctx, in, out)
	case provePolicy:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		var passed bool
		passed, err = proof.Check(ctx, in, out)
		if err == nil && !passed {
			return mismatchExit
		}
	case doctor:
		if len(args) != scanArguments {
			return showUsage(stderr)
		}
		err = operator.Doctor(ctx, args[1], out)
	case guide:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = operator.Guide(out)
	case setup:
		if (len(args) != setupArguments && len(args) != setupClientArguments) || args[1] != installAgents {
			return showUsage(stderr)
		}
		var client string
		if len(args) == setupClientArguments {
			client = args[3]
		}
		err = operator.Setup(ctx, args[2], client, out)
	case reviewCheckout:
		if len(args) != verifyArguments {
			return showUsage(stderr)
		}
		err = usecase.ScanReview(ctx, args[1], args[2], out)
	case scanScope:
		if len(args) != scanArguments {
			return showUsage(stderr)
		}
		err = scan.ScopedCheckout(ctx, args[1], nil, out)
	case scanFiles:
		if len(args) != scanArguments {
			return showUsage(stderr)
		}
		var selection []string
		selection, err = scan.ReadSelection(in)
		if err == nil {
			err = scan.ScopedCheckout(ctx, args[1], selection, out)
		}
	case scanCheckout:
		if len(args) != scanArguments {
			return showUsage(stderr)
		}
		err = scan.Checkout(ctx, args[1], out)
	case scanGo:
		if len(args) != scanArguments {
			return showUsage(stderr)
		}
		err = scan.Go(ctx, args[1], in, out)
	case verify:
		if len(args) != verifyArguments {
			return showUsage(stderr)
		}
		err = usecase.Review(ctx, args[1], args[2], in, out)
	case replay:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = usecase.Replay(ctx, in, out)
	case exportCases:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, report.Cases)
	case exportHTML:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.HTML)
	default:
		return showUsage(stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, "tribunal:", err)
		return failure
	}
	return success
}

func showUsage(out io.Writer) int {
	fmt.Fprintln(out, usageText)
	return usage
}
