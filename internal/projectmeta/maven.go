// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
)

const (
	mavenProject          = "project"
	mavenNamespace        = "http://maven.apache.org/POM/4.0.0"
	mavenParent           = "parent"
	mavenPackaging        = "packaging"
	mavenDependencies     = "dependencies"
	mavenDependency       = "dependency"
	mavenManagement       = "dependencyManagement"
	mavenModules          = "modules"
	mavenModule           = "module"
	mavenProfiles         = "profiles"
	mavenProfile          = "profile"
	mavenBuild            = "build"
	mavenPlugins          = "plugins"
	mavenPlugin           = "plugin"
	mavenPluginManagement = "pluginManagement"
	mavenGroup            = "groupId"
	springBootGroup       = "org.springframework.boot"
	quarkusGroup          = "io.quarkus"
	quarkusPlatformGroup  = "io.quarkus.platform"
)

var errMaven = errors.New("invalid or unsupported Maven POM XML")

type mavenReport struct {
	Version             int  `json:"version"`
	ParentDeclared      bool `json:"parent_declared"`
	PackagingDeclared   bool `json:"packaging_declared"`
	Dependencies        int  `json:"declared_dependencies"`
	ManagedDependencies int  `json:"declared_managed_dependencies"`
	Modules             int  `json:"declared_modules"`
	Profiles            int  `json:"declared_profiles"`
	Plugins             int  `json:"declared_build_plugins"`
	ManagedPlugins      int  `json:"declared_managed_plugins"`
	SpringBootGroup     bool `json:"spring_boot_group_declared,omitzero"`
	QuarkusGroup        bool `json:"quarkus_group_declared,omitzero"`
}

func WriteMaven(ctx context.Context, in io.Reader, out io.Writer) error {
	report := mavenReport{Version: reportVersion}
	if err := readProjectXML(ctx, in, mavenProject, mavenNamespace, errMaven, report.observe); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func (r *mavenReport) observe(path xmlPath, node *xmltree.Node) {
	if mavenFrameworkGroup(path) {
		if value, ok := node.LeafText(); ok {
			r.observeGroup(strings.TrimSpace(value))
		}
	}
	switch {
	case path.matches(mavenParent):
		r.ParentDeclared = true
	case path.matches(mavenPackaging):
		r.PackagingDeclared = true
	case path.matches(mavenDependencies, mavenDependency):
		r.Dependencies++
	case path.matches(mavenManagement, mavenDependencies, mavenDependency):
		r.ManagedDependencies++
	case path.matches(mavenModules, mavenModule):
		r.Modules++
	case path.matches(mavenProfiles, mavenProfile):
		r.Profiles++
	case path.matches(mavenBuild, mavenPlugins, mavenPlugin):
		r.Plugins++
	case path.matches(mavenBuild, mavenPluginManagement, mavenPlugins, mavenPlugin):
		r.ManagedPlugins++
	}
}

func mavenFrameworkGroup(p xmlPath) bool {
	return p.matches(mavenParent, mavenGroup) || p.matches(mavenDependencies, mavenDependency, mavenGroup) || p.matches(mavenManagement, mavenDependencies, mavenDependency, mavenGroup) || p.matches(mavenBuild, mavenPlugins, mavenPlugin, mavenGroup)
}

func (r *mavenReport) observeGroup(value string) {
	switch value {
	case springBootGroup:
		r.SpringBootGroup = true
	case quarkusGroup, quarkusPlatformGroup:
		r.QuarkusGroup = true
	}
}
