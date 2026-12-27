// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
)

func loadProjectXML(ctx context.Context, in io.Reader, invalid error) (*xmltree.Node, error) {
	root, err := xmltree.Load(ctx, in)
	if errors.Is(err, xmltree.ErrDocument) {
		return nil, invalid
	}
	return root, err
}

func readProjectXML(ctx context.Context, in io.Reader, rootName, namespace string, invalid error, visit func(xmlPath, *xmltree.Node)) error {
	root, err := loadProjectXML(ctx, in, invalid)
	if err != nil {
		return err
	}
	if root.Name.Local != rootName || (root.Name.Space != "" && root.Name.Space != namespace) {
		return invalid
	}
	return walkProjectXML(ctx, root, nil, root.Name.Space, invalid, visit)
}

func walkProjectXML(ctx context.Context, node *xmltree.Node, path xmlPath, namespace string, invalid error, visit func(xmlPath, *xmltree.Node)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if node.Name.Space != namespace {
		return invalid
	}
	path = append(path, node.Name)
	visit(path, node)
	for child := range node.Children() {
		if err := walkProjectXML(ctx, child, path, namespace, invalid, visit); err != nil {
			return err
		}
	}
	return nil
}
