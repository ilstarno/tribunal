// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

const checkoutRoot = "."

func Checkout(ctx context.Context, directory string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return fmt.Errorf("open checkout: %w", err)
	}
	defer root.Close()
	state := walkState{root: root, findings: make([]finding, 0)}
	if err := state.walk(ctx, checkoutRoot, 0); err != nil {
		return err
	}
	slices.SortFunc(state.findings, func(a, b finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Rule, b.Rule))
	})
	return json.MarshalWrite(out, docket{Findings: state.findings})
}

func (s *walkState) walk(ctx context.Context, name string, depth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth > maxDepth {
		return errCheckoutLimit
	}
	dir, err := openSafe(s.root, filepath.FromSlash(name))
	if err != nil {
		return fmt.Errorf("open directory %q: %w", name, err)
	}
	defer dir.Close()
	for {
		entries, readErr := dir.ReadDir(directoryBatch)
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			s.entries++
			if s.entries > maxEntries {
				return errCheckoutLimit
			}
			if err := s.visit(ctx, name, entry, depth); err != nil {
				return err
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("list directory %q: %w", name, readErr)
		}
	}
}

func (s *walkState) visit(ctx context.Context, parent string, entry fs.DirEntry, depth int) error {
	child := entry.Name()
	if child == gitDirectory || child == vendorDirectory || !entry.Type().IsRegular() && !entry.IsDir() {
		return nil
	}
	name := path.Join(parent, child)
	if !platform.ValidPath(name) {
		return fmt.Errorf("%w: %q", ErrPath, name)
	}
	if entry.IsDir() {
		return s.walk(ctx, name, depth+1)
	}
	kind := sourceLanguage(child)
	if kind == unsupported || strings.HasSuffix(child, testSuffix) {
		return nil
	}
	if err := s.inspectFile(ctx, name, entry, kind); err != nil {
		return fmt.Errorf("scan %q: %w", name, err)
	}
	return nil
}

func (s *walkState) inspectFile(ctx context.Context, name string, entry fs.DirEntry, kind language) error {
	s.files++
	if s.files > maxCheckoutFiles {
		return errCheckoutLimit
	}
	info, err := entry.Info()
	if err != nil {
		return err
	}
	src, err := readSource(s.root, name, info)
	if err != nil {
		return err
	}
	s.bytes += len(src)
	if s.bytes > maxCheckoutBytes {
		return errCheckoutLimit
	}
	var found []finding
	switch kind {
	case goSource:
		found, err = inspectSource(ctx, name, src)
	case abapSource:
		found, err = inspectABAP(ctx, name, src)
	default:
		found, err = inspectStructured(ctx, name, src, kind)
	}
	if err != nil {
		return err
	}
	if len(s.findings)+len(found) > maxFindings {
		return ErrFindingsLimit
	}
	s.findings = append(s.findings, found...)
	return nil
}
