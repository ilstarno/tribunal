// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/store"
)

func ReviewDeltaCurrentOnlyCount(ctx context.Context, in io.Reader) (int, error) {
	pair, err := store.ReplayPair(ctx, in)
	if err != nil {
		return 0, err
	}
	count := 0
	for kind := range coordinateChanges(pair.Baseline.Findings, pair.Current.Findings) {
		if kind == currentOnly {
			count++
		}
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return count, nil
}
