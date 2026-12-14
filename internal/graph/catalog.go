// Project: Tribunal contributors
// Author: Indrit Zeqiri

package graph

import (
	"context"
	"os"
	"path/filepath"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/platform"
)

type Catalog struct{ root *os.Root }

func New(root *os.Root) Catalog { return Catalog{root: root} }

func (c Catalog) Reference(ctx context.Context, path string) (event.Reference, error) {
	if err := ctx.Err(); err != nil {
		return event.Unchecked, err
	}
	if !platform.ValidPath(path) {
		return event.Unavailable, nil
	}
	info, err := c.root.Lstat(filepath.FromSlash(path))
	if err != nil || !info.Mode().IsRegular() {
		return event.Unavailable, nil
	}
	return event.Present, nil
}
