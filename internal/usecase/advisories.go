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
	manifestGo         = "go"
	manifestNPM        = "npm"
	manifestCargo      = "cargo"
	manifestNuGet      = "nuget"
	manifestPyPI       = "pypi"
	manifestPipInspect = "pip-inspect"
	manifestGradle     = "gradle"
	manifestMavenTree  = "maven-tree"
	manifestComposer   = "composer"
	manifestYarn       = "yarn"
	manifestYarnModern = "yarn-modern"
	manifestPNPM       = "pnpm"
	manifestCycloneDX  = "cyclonedx"
	manifestSPDX       = "spdx"
)

func Advisories(ctx context.Context, request AdvisoryRequest, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	read := manifestReader(request.Format)
	if read == nil {
		return fmt.Errorf("unsupported dependency manifest format %q", request.Format)
	}
	initial, err := os.Lstat(request.Manifest)
	if err != nil {
		return fmt.Errorf("inspect manifest: %w", err)
	}
	if !initial.Mode().IsRegular() {
		return fmt.Errorf("manifest must be a regular file")
	}
	file, err := os.Open(request.Manifest)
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
	return osv.Write(ctx, in, inventory, out, osv.Options{Semver: request.Semver, Coverage: request.Coverage})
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
	case manifestPipInspect:
		return deps.ReadPipInspect
	case manifestGradle:
		return deps.ReadGradle
	case manifestMavenTree:
		return deps.ReadMavenTree
	case manifestComposer:
		return deps.ReadComposer
	case manifestYarn:
		return deps.ReadYarn
	case manifestYarnModern:
		return deps.ReadYarnModern
	case manifestPNPM:
		return deps.ReadPNPM
	case manifestCycloneDX:
		return deps.ReadCycloneDX
	case manifestSPDX:
		return deps.ReadSPDX
	default:
		return nil
	}
}
