// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/store"
)

func Export(ctx context.Context, in io.Reader, out io.Writer, render func(io.Writer, event.Checkpoint) error) error {
	record, err := store.Replay(ctx, in)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return render(out, record)
}
