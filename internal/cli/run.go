package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/ilstarno/tribunal/internal/scan"
	"github.com/ilstarno/tribunal/internal/usecase"
)

type command string

const scanGo command = "scan-go"
const scanArguments = 2
const scanCheckout command = "scan"
const discover command = "capabilities"

const (
	verify          command = "verify"
	replay          command = "replay"
	success                 = 0
	failure                 = 1
	usage                   = 2
	verifyArguments         = 3
	replayArguments         = 1
	usageText               = "usage: tribunal capabilities | tribunal verify CHECKOUT JOURNAL < findings.json | tribunal replay < JOURNAL | tribunal scan CHECKOUT | tribunal scan-go RELATIVE_PATH < SOURCE.go"
)

func Run(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	if len(args) == 0 {
		return showUsage(stderr)
	}
	var err error
	switch command(args[0]) {
	case discover:
		if len(args) != replayArguments {
			return showUsage(stderr)
		}
		err = capabilities(out)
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
