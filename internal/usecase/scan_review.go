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
	return scanReview(ctx, checkout, journal, out, false)
}

func StrictReview(ctx context.Context, checkout, journal string, out io.Writer) error {
	return scanReview(ctx, checkout, journal, out, true)
}

func scanReview(ctx context.Context, checkout, journal string, out io.Writer, strict bool) error {
	root, destination, err := reviewPaths(ctx, checkout, journal)
	if err != nil {
		return err
	}
	var findings bytes.Buffer
	scanning := scan.Checkout
	scanRoot := root
	if strict {
		scanning = scan.StrictDocket
		scanRoot = checkout
	}
	if err := scanning(ctx, scanRoot, &findings); err != nil {
		return err
	}
	return Review(ctx, root, destination, &findings, out)
}
