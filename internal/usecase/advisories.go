// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/ilstarno/tribunal/internal/deps"
	"github.com/ilstarno/tribunal/internal/deps/gomod"
	"github.com/ilstarno/tribunal/internal/deps/npm"
	"github.com/ilstarno/tribunal/internal/deps/osv"
)

const (
	manifestGo     = "go"
	manifestNPM    = "npm"
	manifestCargo  = "cargo"
	manifestNuGet  = "nuget"
	manifestPyPI   = "pypi"
	manifestGradle = "gradle"
)

func Advisories(ctx context.Context, format, manifest string, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	read := manifestReader(format)
	if read == nil {
		return fmt.Errorf("unsupported dependency manifest format %q", format)
	}
	initial, err := os.Lstat(manifest)
	if err != nil {
		return fmt.Errorf("inspect manifest: %w", err)
	}
	if !initial.Mode().IsRegular() {
		return fmt.Errorf("manifest must be a regular file")
	}
	file, err := os.Open(manifest)
	if err != nil {
		return fmt.Errorf("open manifest: %w", err)
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil {
		return fmt.Errorf("inspect opened manifest: %w", err)
	}
	if !current.Mode().IsRegular() || !os.SameFile(initial, current) {
		return fmt.Errorf("manifest changed while opening")
	}
	inventory, err := read(file)
	if err != nil {
		return fmt.Errorf("read dependency inventory: %w", err)
	}
	return osv.Write(ctx, in, inventory, out)
}

func SupportedManifest(format string) bool {
	return manifestReader(format) != nil
}

func manifestReader(format string) func(io.Reader) ([]deps.Dependency, error) {
	switch format {
	case manifestGo:
		return gomod.Read
	case manifestNPM:
		return npm.Read
	case manifestCargo:
		return deps.ReadCargo
	case manifestNuGet:
		return deps.ReadNuGet
	case manifestPyPI:
		return deps.ReadPyPI
	case manifestGradle:
		return deps.ReadGradle
	default:
		return nil
	}
}
