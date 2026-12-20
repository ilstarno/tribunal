// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ssvc

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	maxInputBytes  = 4 << 10
	maxInputDepth  = 4
	reportVersion  = 1
	profile        = "cisa-coordinator-2.0.3"
	callerDeclared = "caller-declared"
)

var errInput = errors.New("invalid or unsupported CISA Coordinator decision input")

type report struct {
	Version  int      `json:"version"`
	Profile  string   `json:"profile"`
	Decision decision `json:"decision"`
	Basis    string   `json:"basis"`
}

func Evaluate(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxInputDepth)
	if !ok {
		return errInput
	}
	value, ok := parse(raw)
	if !ok {
		return errInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	result := lookup(value)
	return json.MarshalWrite(out, report{Version: reportVersion, Profile: profile, Decision: result, Basis: callerDeclared})
}
