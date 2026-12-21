// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"encoding/json/v2"
	"io"
)

func CheckPolicy(ctx context.Context, selected PolicySelection, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !selected.Valid() {
		return errPolicySelection
	}
	input, err := readPolicyRequest(in, selected)
	if err != nil {
		return err
	}
	result, err := assess(ctx, input.Policy.Rules, input.Trace)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, policyReport{Version: schemaVersion, Policy: selected, Assessment: result})
}
