// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"maps"
	"regexp"
	"slices"

	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	angularWorkspaceVersion                    = 1
	maxAngularProjects                         = 128
	maxAngularProjectName                      = 128
	angularProjectName                         = `^(?:@[a-zA-Z0-9._-]+/)?[a-zA-Z0-9._-]+$`
	angularApplication      angularProjectKind = "application"
	angularLibrary          angularProjectKind = "library"
)

var errAngularWorkspace = errors.New("invalid or unsupported Angular workspace manifest")
var validAngularName = regexp.MustCompile(angularProjectName)

type angularProjectKind string

type angularWorkspace struct {
	Version  int            `json:"version"`
	Projects jsontext.Value `json:"projects"`
}

type angularProjectInput struct {
	Kind       angularProjectKind `json:"projectType"`
	Root       jsontext.Value     `json:"root"`
	SourceRoot jsontext.Value     `json:"sourceRoot"`
}

type angularReport struct {
	Version  int              `json:"version"`
	Projects []angularProject `json:"projects"`
}

type angularProject struct {
	Name       string             `json:"name"`
	Kind       angularProjectKind `json:"project_type"`
	Root       string             `json:"root"`
	SourceRoot *string            `json:"source_root,omitzero"`
}

func WriteAngular(ctx context.Context, in io.Reader, out io.Writer) error {
	data, err := readManifest(ctx, in, errAngularWorkspace)
	if err != nil {
		return err
	}
	report, err := readAngularWorkspace(data)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readAngularWorkspace(data []byte) (angularReport, error) {
	var workspace angularWorkspace
	if json.Unmarshal(data, &workspace) != nil || workspace.Version != angularWorkspaceVersion {
		return angularReport{}, errAngularWorkspace
	}
	projects := make(map[string]jsontext.Value)
	if workspace.Projects != nil && (workspace.Projects.Kind() != objectKind ||
		json.Unmarshal(workspace.Projects, &projects) != nil || len(projects) > maxAngularProjects) {
		return angularReport{}, errAngularWorkspace
	}
	report := angularReport{Version: reportVersion, Projects: make([]angularProject, 0, len(projects))}
	for _, name := range slices.Sorted(maps.Keys(projects)) {
		project, ok := readAngularProject(name, projects[name])
		if !ok {
			return angularReport{}, errAngularWorkspace
		}
		report.Projects = append(report.Projects, project)
	}
	return report, nil
}

func readAngularProject(name string, raw jsontext.Value) (angularProject, bool) {
	if len(name) > maxAngularProjectName || !validAngularName.MatchString(name) || raw.Kind() != objectKind {
		return angularProject{}, false
	}
	var input angularProjectInput
	if json.Unmarshal(raw, &input) != nil || (input.Kind != angularApplication && input.Kind != angularLibrary) {
		return angularProject{}, false
	}
	root, ok := readAngularPath(input.Root)
	if !ok {
		return angularProject{}, false
	}
	project := angularProject{Name: name, Kind: input.Kind, Root: root}
	if input.SourceRoot != nil {
		source, ok := readAngularPath(input.SourceRoot)
		if !ok {
			return angularProject{}, false
		}
		project.SourceRoot = &source
	}
	return project, true
}

func readAngularPath(value jsontext.Value) (string, bool) {
	path, ok := manifestString(value)
	return path, ok && (path == "" || platform.ValidCoordinatePath(path))
}
