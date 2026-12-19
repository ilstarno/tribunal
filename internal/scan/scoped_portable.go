//go:build (!linux && !windows) || (!amd64 && !arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"errors"
	"io"
)

var errStrictScopeUnavailable = errors.New("strict checkout scope is available on Linux and Windows amd64 or arm64")

func ScopedFiles(ctx context.Context, directory string, _ io.Reader, out io.Writer) error {
	return ScopedCheckout(ctx, directory, nil, out)
}

func ScopedCheckout(ctx context.Context, _ string, _ []string, _ io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errStrictScopeUnavailable
}

func StrictDocket(ctx context.Context, directory string, out io.Writer) error {
	return ScopedCheckout(ctx, directory, nil, out)
}
