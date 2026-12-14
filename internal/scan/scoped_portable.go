//go:build !linux || (!amd64 && !arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"errors"
	"io"
)

var errStrictScopeUnavailable = errors.New("strict checkout scope is available on Linux amd64 and arm64")

func ScopedFiles(ctx context.Context, directory string, _ io.Reader, out io.Writer) error {
	return ScopedCheckout(ctx, directory, nil, out)
}

func ScopedCheckout(ctx context.Context, _ string, _ []string, _ io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errStrictScopeUnavailable
}
