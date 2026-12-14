// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"bytes"
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/scan"
)

func ScanReview(ctx context.Context, checkout, journal string, out io.Writer) error {
	root, destination, err := reviewPaths(ctx, checkout, journal)
	if err != nil {
		return err
	}
	var findings bytes.Buffer
	if err := scan.Checkout(ctx, root, &findings); err != nil {
		return err
	}
	return Review(ctx, root, destination, &findings, out)
}
