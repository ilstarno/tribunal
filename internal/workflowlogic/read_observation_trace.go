// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

func readObservationTrace[T any](ctx context.Context, in io.Reader, invalid error) (T, error) {
	var trace T
	if err := ctx.Err(); err != nil {
		return trace, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return trace, invalid
	}
	if json.Unmarshal(raw, &trace, json.RejectUnknownMembers(true)) != nil {
		return trace, invalid
	}
	return trace, ctx.Err()
}

func validObservationTrace[T any](version uint32, retained history, observations []T) bool {
	return version == schemaVersion && validHistory(retained) &&
		observations != nil && len(observations) <= maxEvents
}
