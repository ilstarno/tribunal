// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

import (
	"context"
	"encoding/json/v2"
	"io"
)

func Ask(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	catalog := questions()
	answers, err := readAnswers(in, catalog)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, summarize(catalog, answers))
}
