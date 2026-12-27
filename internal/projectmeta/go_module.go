// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/deps/gomod"
)

var errGoModule = errors.New("invalid or unsupported Go module declaration")

type goModuleReport struct {
	Version   int    `json:"version"`
	GoVersion string `json:"declared_go_version,omitempty"`
	Toolchain string `json:"declared_toolchain,omitempty"`
	Direct    int    `json:"declared_direct_requirements"`
	Indirect  int    `json:"declared_indirect_requirements"`
}

func WriteGoModule(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(in, manifestBytes+1))
	if err != nil {
		return err
	}
	if len(body) > manifestBytes {
		return errGoModule
	}
	manifest, err := gomod.ReadManifest(bytes.NewReader(body))
	if err != nil {
		return errGoModule
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, goModuleReport{Version: reportVersion, GoVersion: manifest.GoVersion, Toolchain: manifest.Toolchain, Direct: len(manifest.Direct), Indirect: manifest.Indirect})
}
