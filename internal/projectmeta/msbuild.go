// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/v2"
	"encoding/xml"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
)

const (
	msbuildProject          = "Project"
	msbuildNamespace        = "http://schemas.microsoft.com/developer/msbuild/2003"
	msbuildSDK              = "Sdk"
	msbuildWebSDK           = "Microsoft.NET.Sdk.Web"
	msbuildPropertyGroup    = "PropertyGroup"
	msbuildItemGroup        = "ItemGroup"
	msbuildTargetFramework  = "TargetFramework"
	msbuildTargetFrameworks = "TargetFrameworks"
	msbuildLegacyFramework  = "TargetFrameworkVersion"
	msbuildPackageReference = "PackageReference"
	msbuildProjectReference = "ProjectReference"
	msbuildImport           = "Import"
	msbuildImportGroup      = "ImportGroup"
	msbuildTarget           = "Target"
)

var errMSBuild = errors.New("invalid or unsupported MSBuild project XML")

type msbuildReport struct {
	Version             int  `json:"version"`
	RootSDKDeclared     bool `json:"root_sdk_declared"`
	SDKElements         int  `json:"declared_sdk_elements"`
	PropertyGroups      int  `json:"declared_property_groups"`
	ItemGroups          int  `json:"declared_item_groups"`
	FrameworkProperties int  `json:"declared_framework_properties"`
	PackageReferences   int  `json:"declared_package_references"`
	ProjectReferences   int  `json:"declared_project_references"`
	Imports             int  `json:"declared_imports"`
	Targets             int  `json:"declared_targets"`
	WebSDK              bool `json:"web_sdk_declared,omitzero"`
}

func WriteMSBuild(ctx context.Context, in io.Reader, out io.Writer) error {
	report := msbuildReport{Version: reportVersion}
	if err := readProjectXML(ctx, in, msbuildProject, msbuildNamespace, errMSBuild, report.observe); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func (r *msbuildReport) observe(path xmlPath, node *xmltree.Node) {
	switch {
	case path.matches():
		for _, attr := range node.Attributes {
			if attr.Name == (xml.Name{Local: msbuildSDK}) {
				r.RootSDKDeclared = true
				if attr.Value == msbuildWebSDK {
					r.WebSDK = true
				}
			}
		}
	case path.matches(msbuildSDK):
		r.SDKElements++
	case path.matches(msbuildPropertyGroup):
		r.PropertyGroups++
	case path.matches(msbuildItemGroup):
		r.ItemGroups++
	case path.matches(msbuildPropertyGroup, msbuildTargetFramework), path.matches(msbuildPropertyGroup, msbuildTargetFrameworks), path.matches(msbuildPropertyGroup, msbuildLegacyFramework):
		r.FrameworkProperties++
	case path.matches(msbuildItemGroup, msbuildPackageReference):
		r.PackageReferences++
	case path.matches(msbuildItemGroup, msbuildProjectReference):
		r.ProjectReferences++
	case path.matches(msbuildImport), path.matches(msbuildImportGroup, msbuildImport):
		r.Imports++
	case path.matches(msbuildTarget):
		r.Targets++
	}
}
