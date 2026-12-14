// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/report"
)

func DisclosureDraft(ctx context.Context, rawID string, in io.Reader, out io.Writer) error {
	id, err := casefile.ParseID(rawID)
	if err != nil {
		return err
	}
	return Export(ctx, in, out, func(out io.Writer, entry event.Checkpoint) error {
		return report.DisclosureDraft(out, entry, id)
	})
}
