// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

import (
	"context"
	"encoding/xml"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
	"github.com/ilstarno/tribunal/internal/reviewmeta"
)

var (
	packageID  = regexp.MustCompile(packageIDPattern)
	advisoryID = regexp.MustCompile(advisoryIDPattern)
)

func readManifest(ctx context.Context, root *xmltree.Node, catalog reviewmeta.Catalog) (manifest, error) {
	if !unqualified(root, packageRoot) || len(strings.TrimSpace(root.DirectText())) != 0 {
		return manifest{}, ErrPackage
	}
	attributes, ok := readAttributes(root, idAttribute, versionAttribute, revisionAttribute)
	if !ok || !packageID.MatchString(attributes[idAttribute]) || attributes[versionAttribute] != versionText {
		return manifest{}, ErrPackage
	}
	revisionText := attributes[revisionAttribute]
	revision, err := strconv.ParseUint(revisionText, decimalBase, revisionBits)
	if err != nil || revision == 0 || len(revisionText) > maxRevisionDigits || strconv.FormatUint(revision, decimalBase) != revisionText {
		return manifest{}, ErrPackage
	}
	pack := manifest{ID: attributes[idAttribute], Revision: uint32(revision), Rules: []string{}, Advisories: []string{}}
	var title, scope bool
	for child := range root.Children() {
		if err := ctx.Err(); err != nil {
			return manifest{}, err
		}
		switch {
		case unqualified(child, titleElement):
			if title || scope || !validText(child, maxTitleBytes) {
				return manifest{}, ErrPackage
			}
			title = true
		case unqualified(child, scopeElement):
			if !title || scope || !validText(child, maxScopeBytes) {
				return manifest{}, ErrPackage
			}
			scope = true
		case unqualified(child, ruleElement):
			ref, ok := readReference(child)
			if _, known := catalog.PackageID(ref); !scope || !ok || !known || !addReference(&pack.Rules, ref) {
				return manifest{}, ErrPackage
			}
		case unqualified(child, advisoryElement):
			ref, ok := readReference(child)
			if !scope || !ok || !advisoryID.MatchString(ref) || !addReference(&pack.Advisories, ref) {
				return manifest{}, ErrPackage
			}
		default:
			return manifest{}, ErrPackage
		}
		if len(pack.Rules)+len(pack.Advisories) > maxReferences {
			return manifest{}, ErrPackage
		}
	}
	if !title || !scope || len(pack.Rules)+len(pack.Advisories) == 0 {
		return manifest{}, ErrPackage
	}
	slices.Sort(pack.Rules)
	slices.Sort(pack.Advisories)
	return pack, nil
}

func unqualified(node *xmltree.Node, name string) bool {
	return node != nil && node.Name == (xml.Name{Local: name}) && node.Lexical == node.Name
}

func readAttributes(node *xmltree.Node, names ...string) (map[string]string, bool) {
	if len(node.Attributes) != len(names) {
		return nil, false
	}
	values := make(map[string]string, len(names))
	for _, attr := range node.Attributes {
		if len(attr.Name.Space) != 0 || attr.Lexical != attr.Name || !slices.Contains(names, attr.Name.Local) {
			return nil, false
		}
		values[attr.Name.Local] = attr.Value
	}
	return values, len(values) == len(names)
}

func validText(node *xmltree.Node, limit int) bool {
	text, ok := node.LeafText()
	return len(node.Attributes) == 0 && ok && len(text) <= limit && len(strings.TrimSpace(text)) != 0 &&
		!strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}

func readReference(node *xmltree.Node) (string, bool) {
	values, ok := readAttributes(node, refAttribute)
	text, leaf := node.LeafText()
	return values[refAttribute], ok && leaf && len(strings.TrimSpace(text)) == 0
}

func addReference(references *[]string, ref string) bool {
	if slices.Contains(*references, ref) {
		return false
	}
	*references = append(*references, ref)
	return true
}
