// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
)

const (
	apackURI             = "http://www.sap.com/abapxml"
	apackFormatVersion   = "1.0"
	apackXMLNS           = "xmlns"
	apackXML             = "xml"
	apackXMLVersion      = "version"
	apackEnvelope        = "abap"
	apackValues          = "values"
	apackData            = "DATA"
	apackDependencies    = "DEPENDENCIES"
	apackItem            = "item"
	apackGroup           = "GROUP_ID"
	apackArtifact        = "ARTIFACT_ID"
	apackVersion         = "VERSION"
	apackRepo            = "REPOSITORY_TYPE"
	apackURL             = "GIT_URL"
	apackTarget          = "TARGET_PACKAGE"
	apackRepoAbapGit     = "abapGit"
	apackMaxDependencies = 256
	apackMaxText         = 4096
	apackWhitespace      = " \t\r\n"
)

var (
	errAPACK        = errors.New("invalid APACK project manifest")
	apackCoordinate = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)
	apackNumeral    = regexp.MustCompile(`^[0-9][a-zA-Z0-9_.+-]{0,127}$`)
)

type apackPackage struct {
	Group    string `json:"group_id"`
	Artifact string `json:"artifact_id"`
	Version  string `json:"declared_version,omitempty"`
}

type apackReport struct {
	Version      int            `json:"version"`
	Project      apackPackage   `json:"project"`
	Dependencies []apackPackage `json:"dependencies"`
}

func WriteAPACK(ctx context.Context, in io.Reader, out io.Writer) error {
	root, err := loadProjectXML(ctx, in, errAPACK)
	if err != nil {
		return err
	}
	report, err := readAPACK(root)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readAPACK(root *xmltree.Node) (apackReport, error) {
	if !validAPACKRoot(root) {
		return apackReport{}, errAPACK
	}
	values, ok := onlyAPACKChild(root, xml.Name{Space: root.Lexical.Space, Local: apackValues})
	if !ok {
		return apackReport{}, errAPACK
	}
	data, ok := onlyAPACKChild(values, xml.Name{Local: apackData})
	if !ok {
		return apackReport{}, errAPACK
	}
	report := apackReport{Version: reportVersion, Dependencies: []apackPackage{}}
	project, dependencies, ok := readAPACKPackage(data, true)
	if !ok || project.Version == "" {
		return apackReport{}, errAPACK
	}
	report.Project = project
	if dependencies != nil {
		if !blankAPACKContainer(dependencies) {
			return apackReport{}, errAPACK
		}
		seen := make(map[[2]string]bool)
		for child := range dependencies.Children() {
			if child.Lexical != (xml.Name{Local: apackItem}) || len(child.Attributes) != 0 || len(report.Dependencies) >= apackMaxDependencies {
				return apackReport{}, errAPACK
			}
			pkg, _, ok := readAPACKPackage(child, false)
			key := [2]string{pkg.Group, pkg.Artifact}
			if !ok || seen[key] {
				return apackReport{}, errAPACK
			}
			seen[key] = true
			report.Dependencies = append(report.Dependencies, pkg)
		}
	}
	slices.SortFunc(report.Dependencies, func(a, b apackPackage) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Artifact, b.Artifact))
	})
	return report, nil
}

func validAPACKRoot(node *xmltree.Node) bool {
	prefix := node.Lexical.Space
	if node.Name != (xml.Name{Space: apackURI, Local: apackEnvelope}) || prefix == "" || prefix == apackXML || prefix == apackXMLNS || len(node.Attributes) != 2 {
		return false
	}
	namespace, version := false, false
	for _, attr := range node.Attributes {
		switch {
		case attr.Lexical == (xml.Name{Space: apackXMLNS, Local: prefix}) && attr.Value == apackURI:
			namespace = true
		case attr.Lexical == (xml.Name{Local: apackXMLVersion}) && attr.Value == apackFormatVersion:
			version = true
		default:
			return false
		}
	}
	return namespace && version
}

func blankAPACKContainer(node *xmltree.Node) bool {
	return strings.Trim(node.DirectText(), apackWhitespace) == ""
}

func onlyAPACKChild(parent *xmltree.Node, name xml.Name) (*xmltree.Node, bool) {
	if !blankAPACKContainer(parent) {
		return nil, false
	}
	var result *xmltree.Node
	for child := range parent.Children() {
		if result != nil || child.Lexical != name || len(child.Attributes) != 0 {
			return nil, false
		}
		result = child
	}
	return result, result != nil
}

func readAPACKPackage(node *xmltree.Node, project bool) (apackPackage, *xmltree.Node, bool) {
	var pkg apackPackage
	if !blankAPACKContainer(node) {
		return pkg, nil, false
	}
	var dependencies *xmltree.Node
	seen := make(map[string]bool)
	for child := range node.Children() {
		name := child.Lexical.Local
		if child.Lexical.Space != "" || len(child.Attributes) != 0 || seen[name] {
			return pkg, nil, false
		}
		seen[name] = true
		if name == apackDependencies && project {
			dependencies = child
			continue
		}
		value, ok := child.LeafText()
		if !ok || len(value) > apackMaxText {
			return pkg, nil, false
		}
		value = strings.TrimSpace(value)
		switch name {
		case apackGroup:
			pkg.Group = value
		case apackArtifact:
			pkg.Artifact = value
		case apackVersion:
			if !apackNumeral.MatchString(value) {
				return pkg, nil, false
			}
			pkg.Version = value
		case apackRepo:
			if !project || value != apackRepoAbapGit {
				return pkg, nil, false
			}
		case apackURL:
		case apackTarget:
			if project {
				return pkg, nil, false
			}
		default:
			return pkg, nil, false
		}
	}
	return pkg, dependencies, validAPACKPackage(pkg)
}

func validAPACKPackage(pkg apackPackage) bool {
	if len(pkg.Group) > 128 || !apackCoordinate.MatchString(pkg.Artifact) {
		return false
	}
	for segment := range strings.SplitSeq(pkg.Group, "/") {
		if !apackCoordinate.MatchString(segment) {
			return false
		}
	}
	return true
}
