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
	pythonProject      = "project"
	pythonBuildSystem  = "build-system"
	pythonRequires     = "requires"
	pythonDynamic      = "dynamic"
	pythonOptional     = "optional-dependencies"
	pythonGroups       = "dependency-groups"
	pythonIncludeGroup = "include-group"
	pythonTool         = "tool"
	pythonScripts      = "scripts"
	pythonGUIScripts   = "gui-scripts"
	pythonEntryPoints  = "entry-points"
)

type pythonReport struct {
	Version           int  `json:"version"`
	Project           bool `json:"project_declared"`
	BuildSystem       bool `json:"build_system_declared"`
	BuildRequirements int  `json:"declared_build_requirements"`
	Dependencies      int  `json:"declared_dependencies"`
	OptionalGroups    int  `json:"declared_optional_groups"`
	OptionalDeps      int  `json:"declared_optional_dependencies"`
	DependencyGroups  int  `json:"declared_dependency_groups"`
	GroupDeps         int  `json:"declared_group_dependencies"`
	GroupIncludes     int  `json:"declared_group_includes"`
	DynamicFields     int  `json:"declared_dynamic_fields"`
	Tools             int  `json:"declared_tool_sections"`
	Scripts           int  `json:"declared_scripts"`
	GUIScripts        int  `json:"declared_gui_scripts"`
	EntryPointGroups  int  `json:"declared_entry_point_groups"`
}

func WritePyProject(ctx context.Context, in io.Reader, out io.Writer) error {
	root, err := tomltree.Load(ctx, in)
	if err != nil {
		return err
	}
	report := pythonReport{Version: reportVersion}
	project, err := root.Table(pythonProject)
	if err != nil {
		return err
	}
	build, err := root.Table(pythonBuildSystem)
	if err != nil {
		return err
	}
	report.Project, report.BuildSystem = project != nil, build != nil
	if err := countStringFields(project, countField{tomlDependencies, &report.Dependencies}, countField{pythonDynamic, &report.DynamicFields}); err != nil {
		return err
	}
	if err := countStringFields(build, countField{pythonRequires, &report.BuildRequirements}); err != nil {
		return err
	}
	if err := countTables(ctx, project, countField{pythonScripts, &report.Scripts}, countField{pythonGUIScripts, &report.GUIScripts}, countField{pythonEntryPoints, &report.EntryPointGroups}); err != nil {
		return err
	}
	if err := countTables(ctx, root, countField{pythonTool, &report.Tools}); err != nil {
		return err
	}
	if err := report.readGroups(project, root); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func (r *pythonReport) readGroups(project, root tomltree.Table) error {
	optional, err := project.Table(pythonOptional)
	if err != nil {
		return err
	}
	r.OptionalGroups = len(optional)
	for name := range optional {
		count, err := optional.StringCount(name)
		if err != nil {
			return err
		}
		r.OptionalDeps += count
	}
	groups, err := root.Table(pythonGroups)
	if err != nil {
		return err
	}
	r.DependencyGroups = len(groups)
	for _, group := range groups {
		items, ok := group.([]any)
		if !ok {
			return tomltree.ErrDocument
		}
		for _, item := range items {
			switch value := item.(type) {
			case string:
				r.GroupDeps++
			case map[string]any:
				if _, ok := value[pythonIncludeGroup].(string); !ok || len(value) != 1 {
					return tomltree.ErrDocument
				}
				r.GroupIncludes++
			default:
				return tomltree.ErrDocument
			}
		}
	}
	return nil
}
