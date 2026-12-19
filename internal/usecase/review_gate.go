// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/store"
)

func ReviewCandidateCount(ctx context.Context, in io.Reader) (int, error) {
	record, err := store.Replay(ctx, in)
	if err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return len(record.Findings), nil
}
