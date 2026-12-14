//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

func (s *scopedState) selectFiles(ctx context.Context, root *os.File, names []string) error {
	for _, name := range names {
		if !platform.ValidPath(name) || strings.Count(name, "/") > maxDepth {
			return ErrPath
		}
		if err := s.selectFile(ctx, root, strings.Split(name, "/"), ""); err != nil {
			return fmt.Errorf("scan listed file %q: %w", name, err)
		}
	}
	return nil
}

func (s *scopedState) selectFile(ctx context.Context, parent *os.File, segments []string, prefix string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.scanner.entries++
	if s.scanner.entries > maxEntries {
		return errCheckoutLimit
	}
	name := segments[0]
	if hardExcluded(name) {
		s.coverage.Excluded++
		return nil
	}
	rel := name
	if prefix != "" {
		rel = prefix + "/" + name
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
	if len(segments) == 1 {
		if info.IsDir() {
			return ErrPath
		}
		return s.inspectScoped(ctx, probe, rel, info)
	}
	if !info.IsDir() {
		return ErrPath
	}
	dir, err := scopeAt(probe, checkoutRoot, directoryFlags)
	if err != nil {
		return err
	}
	defer dir.Close()
	return s.selectFile(ctx, dir, segments[1:], rel)
}
