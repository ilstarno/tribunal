// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/document/tomltree"
)

const (
	cargoPackage  = "package"
	cargoTarget   = "target"
	cargoFeatures = "features"
	cargoMembers  = "members"
	cargoExclude  = "exclude"
	cargoDefaults = "default-members"
	cargoLibrary  = "lib"
)

type cargoReport struct {
	Version         int  `json:"version"`
	Package         bool `json:"package_declared"`
	Workspace       bool `json:"workspace_declared"`
	Library         bool `json:"library_declared"`
	Dependencies    int  `json:"declared_dependencies"`
	Development     int  `json:"declared_dev_dependencies"`
	Build           int  `json:"declared_build_dependencies"`
	WorkspaceDeps   int  `json:"declared_workspace_dependencies"`
	Targets         int  `json:"declared_target_sections"`
	TargetDeps      int  `json:"declared_target_dependencies"`
	TargetDevDeps   int  `json:"declared_target_dev_dependencies"`
	TargetBuildDeps int  `json:"declared_target_build_dependencies"`
	Features        int  `json:"declared_features"`
	Members         int  `json:"declared_workspace_members"`
	Excluded        int  `json:"declared_workspace_exclusions"`
	DefaultMembers  int  `json:"declared_workspace_default_members"`
}

func WriteCargo(ctx context.Context, in io.Reader, out io.Writer) error {
	root, err := tomltree.Load(ctx, in)
	if err != nil {
		return err
	}
	report := cargoReport{Version: reportVersion}
	if err := report.read(ctx, root); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func (r *cargoReport) read(ctx context.Context, root tomltree.Table) error {
	pkg, err := root.Table(cargoPackage)
	if err != nil {
		return err
	}
	workspace, err := root.Table(tomlWorkspace)
	if err != nil {
		return err
	}
	library, err := root.Table(cargoLibrary)
	if err != nil {
		return err
	}
	r.Package, r.Workspace, r.Library = pkg != nil, workspace != nil, library != nil
	if err := countCargoDeps(root, &r.Dependencies, &r.Development, &r.Build); err != nil {
		return err
	}
	deps, err := countCargoSection(workspace, tomlDependencies)
	if err != nil {
		return err
	}
	r.WorkspaceDeps = deps
	if err := countStringFields(workspace, countField{cargoMembers, &r.Members}, countField{cargoExclude, &r.Excluded}, countField{cargoDefaults, &r.DefaultMembers}); err != nil {
		return err
	}
	features, err := root.Table(cargoFeatures)
	if err != nil {
		return err
	}
	r.Features = len(features)
	for name := range features {
		if _, err := features.StringCount(name); err != nil {
			return err
		}
	}
	return r.readTargets(ctx, root)
}

func (r *cargoReport) readTargets(ctx context.Context, root tomltree.Table) error {
	targets, err := root.Table(cargoTarget)
	if err != nil {
		return err
	}
	r.Targets = len(targets)
	for name := range targets {
		if err := ctx.Err(); err != nil {
			return err
		}
		target, err := targets.Table(name)
		if err != nil {
			return err
		}
		if err := countCargoDeps(target, &r.TargetDeps, &r.TargetDevDeps, &r.TargetBuildDeps); err != nil {
			return err
		}
	}
	return nil
}

func countCargoDeps(table tomltree.Table, runtime, dev, build *int) error {
	for _, field := range [...]countField{
		{tomlDependencies, runtime}, {tomlDevDependencies, dev}, {tomlBuildDeps, build},
	} {
		count, err := countCargoSection(table, field.name)
		if err != nil {
			return err
		}
		*field.destination += count
	}
	return nil
}

func countCargoSection(table tomltree.Table, name string) (int, error) {
	deps, err := table.Table(name)
	if err != nil {
		return 0, err
	}
	for _, value := range deps {
		switch value.(type) {
		case string, map[string]any:
		default:
			return 0, tomltree.ErrDocument
		}
	}
	return len(deps), nil
}
