//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
	"github.com/ilstarno/tribunal/internal/scan/ignore"
)

const hiddenPrefix = "."

type scopedState struct {
	descriptors *os.File
	policy      ignore.Policy
	coverage    scopeCoverage
	scanner     walkState
}

func (s *scopedState) walk(ctx context.Context, parent *os.File, parentPath string, depth int) error {
	if depth > maxDepth {
		return errCheckoutLimit
	}
	names, err := s.childNames(ctx, parent)
	if err != nil {
		return fmt.Errorf("list directory %q: %w", parentPath, err)
	}
	for _, name := range names {
		rel := path.Join(parentPath, name)
		if err := s.visitScoped(ctx, parent, name, rel, depth); err != nil {
			return fmt.Errorf("scan %q: %w", rel, err)
		}
	}
	return nil
}

func (s *scopedState) childNames(ctx context.Context, parent *os.File) ([]string, error) {
	var names []string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch, err := parent.Readdirnames(directoryBatch)
		s.scanner.entries += len(batch)
		if s.scanner.entries > maxEntries {
			return nil, errCheckoutLimit
		}
		names = append(names, batch...)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(names)
	return names, nil
}

func (s *scopedState) visitScoped(ctx context.Context, parent *os.File, name, rel string, depth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if hardExcluded(name) {
		s.coverage.Excluded++
		return nil
	}
	if !platform.ValidPath(rel) {
		return ErrPath
	}
	probe, err := scopeAt(parent, name, probeFlags)
	if err != nil {
		return err
	}
	defer probe.Close()
	info, err := probe.Stat()
	if err != nil {
		return err
	}
	if s.skip(rel, info) {
		return nil
	}
	if !info.IsDir() {
		return s.inspectScoped(ctx, probe, rel, info)
	}
	dir, err := scopeAt(probe, checkoutRoot, directoryFlags)
	if err != nil {
		return err
	}
	defer dir.Close()
	return s.walk(ctx, dir, rel, depth+1)
}

func (s *scopedState) skip(rel string, info fs.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		s.coverage.Symlinks++
		return true
	}
	if s.policy.Excludes(rel, info.IsDir()) {
		s.coverage.Excluded++
		return true
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		s.coverage.Unsupported++
		return true
	}
	return false
}

func hardExcluded(name string) bool {
	return strings.HasPrefix(name, hiddenPrefix) || name == vendorDirectory
}

func (s *scopedState) inspectScoped(ctx context.Context, probe *os.File, rel string, info fs.FileInfo) error {
	leaf := path.Base(rel)
	kind := sourceLanguage(leaf)
	if kind == unsupported || strings.HasSuffix(leaf, testSuffix) {
		s.coverage.Unsupported++
		return nil
	}
	if info.Size() > maxSourceBytes {
		s.coverage.Oversized++
		return nil
	}
	s.scanner.files++
	if s.scanner.files > maxCheckoutFiles {
		return errCheckoutLimit
	}
	source, err := readScopedFile(s.descriptors, probe, info, maxSourceBytes)
	if err != nil {
		return err
	}
	if err := s.scanner.inspectBytes(ctx, rel, source, kind); err != nil {
		return err
	}
	s.coverage.Scanned++
	return nil
}
