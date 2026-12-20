// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	apackURI             = "http://www.sap.com/abapxml"
	apackFormatVersion   = "1.0"
	apackBOM             = "\xef\xbb\xbf"
	apackXML             = "xml"
	apackXMLNS           = "xmlns"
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
)

var (
	errAPACK         = errors.New("invalid APACK project manifest")
	apackDeclaration = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*("1\.0"|'1\.0')([ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*("(?i:utf-8)"|'(?i:utf-8)'))?[ \t\r\n]*$`)
	apackCoordinate  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)
	apackNumeral     = regexp.MustCompile(`^[0-9][a-zA-Z0-9_.+-]{0,127}$`)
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

type apackFrame struct {
	name   xml.Name
	fields map[string]bool
	value  strings.Builder
	pkg    apackPackage
}

func WriteAPACK(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(in, manifestBytes+1))
	if err != nil {
		return err
	}
	if len(body) > manifestBytes || !utf8.Valid(body) || bytes.ContainsFunc(body, outsideAPACKXML) {
		return errAPACK
	}
	report, err := readAPACK(bytes.TrimPrefix(body, []byte(apackBOM)))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func outsideAPACKXML(r rune) bool {
	return (r < ' ' && r != '\t' && r != '\r' && r != '\n') || r == '\uFFFE' || r == '\uFFFF'
}

func readAPACK(body []byte) (apackReport, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	report := apackReport{Version: reportVersion, Dependencies: []apackPackage{}}
	seen := make(map[[2]string]bool)
	stack := make([]*apackFrame, 0, 6)
	root, prefix := false, ""
	for {
		offset := d.InputOffset()
		token, err := d.RawToken()
		if err == io.EOF && root && len(stack) == 0 {
			slices.SortFunc(report.Dependencies, func(a, b apackPackage) int {
				return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Artifact, b.Artifact))
			})
			return report, nil
		}
		if err != nil {
			return apackReport{}, errAPACK
		}
		switch item := token.(type) {
		case xml.StartElement:
			if len(stack) == 0 {
				if root || !validAPACKRoot(item) {
					return apackReport{}, errAPACK
				}
				root, prefix = true, item.Name.Space
			} else if !validAPACKChild(stack[len(stack)-1], item, prefix) {
				return apackReport{}, errAPACK
			}
			stack = append(stack, &apackFrame{name: item.Name, fields: make(map[string]bool)})
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1].name != item.Name {
				return apackReport{}, errAPACK
			}
			frame := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !closeAPACKFrame(frame, stack, &report, seen) {
				return apackReport{}, errAPACK
			}
		case xml.CharData:
			if len(stack) > 0 && apackScalar(stack[len(stack)-1].name.Local) {
				frame := stack[len(stack)-1]
				if frame.value.Len()+len(item) > apackMaxText {
					return apackReport{}, errAPACK
				}
				frame.value.Write(item)
			} else if len(bytes.Trim(item, " \t\r\n")) != 0 {
				return apackReport{}, errAPACK
			}
		case xml.ProcInst:
			if offset != 0 || item.Target != apackXML || !apackDeclaration.Match(item.Inst) {
				return apackReport{}, errAPACK
			}
		case xml.Comment:
		default:
			return apackReport{}, errAPACK
		}
	}
}

func validAPACKRoot(item xml.StartElement) bool {
	if item.Name.Local != apackEnvelope || item.Name.Space == "" || item.Name.Space == apackXML ||
		item.Name.Space == apackXMLNS || len(item.Attr) != 2 {
		return false
	}
	namespace := xml.Name{Space: apackXMLNS, Local: item.Name.Space}
	version := xml.Name{Local: apackXMLVersion}
	hasNamespace, hasVersion := false, false
	for _, attr := range item.Attr {
		switch {
		case attr.Name == namespace && attr.Value == apackURI && !hasNamespace:
			hasNamespace = true
		case attr.Name == version && attr.Value == apackFormatVersion && !hasVersion:
			hasVersion = true
		default:
			return false
		}
	}
	return hasNamespace && hasVersion
}

func validAPACKChild(parent *apackFrame, item xml.StartElement, prefix string) bool {
	name := item.Name.Local
	if len(item.Attr) != 0 || (parent.fields[name] && name != apackItem) {
		return false
	}
	space := ""
	var valid bool
	switch parent.name.Local {
	case apackEnvelope:
		space, valid = prefix, name == apackValues
	case apackValues:
		valid = name == apackData
	case apackData:
		valid = name == apackDependencies || (name != apackTarget && apackScalar(name))
	case apackDependencies:
		valid = name == apackItem
	case apackItem:
		valid = name != apackRepo && apackScalar(name)
	}
	if !valid || item.Name.Space != space {
		return false
	}
	parent.fields[name] = true
	return true
}

func apackScalar(name string) bool {
	switch name {
	case apackGroup, apackArtifact, apackVersion, apackRepo, apackURL, apackTarget:
		return true
	default:
		return false
	}
}

func closeAPACKFrame(frame *apackFrame, stack []*apackFrame, report *apackReport, seen map[[2]string]bool) bool {
	switch frame.name.Local {
	case apackEnvelope:
		return frame.fields[apackValues]
	case apackValues:
		return frame.fields[apackData]
	case apackData:
		report.Project = frame.pkg
		return validAPACKPackage(frame.pkg) && frame.pkg.Version != ""
	case apackItem:
		pkg := frame.pkg
		key := [2]string{pkg.Group, pkg.Artifact}
		if len(report.Dependencies) >= apackMaxDependencies || seen[key] || !validAPACKPackage(pkg) {
			return false
		}
		seen[key] = true
		report.Dependencies = append(report.Dependencies, pkg)
	case apackRepo:
		return strings.TrimSpace(frame.value.String()) == apackRepoAbapGit
	case apackGroup, apackArtifact, apackVersion:
		pkg := &stack[len(stack)-1].pkg
		value := strings.TrimSpace(frame.value.String())
		switch frame.name.Local {
		case apackGroup:
			pkg.Group = value
		case apackArtifact:
			pkg.Artifact = value
		case apackVersion:
			if !apackNumeral.MatchString(value) {
				return false
			}
			pkg.Version = value
		}
	}
	return true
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
