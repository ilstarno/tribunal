// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

const invalidJournalSuffix = ". "

var (
	errOutput      = errors.New("journal directory must be outside the checkout")
	errJournalName = errors.New("journal filename must be portable")
	errDirectory   = errors.New("expected a directory")
)

func reviewPaths(ctx context.Context, checkout, destination string) (string, string, error) {
	base := filepath.Base(destination)
	if !platform.ValidPath(base) || strings.TrimRight(base, invalidJournalSuffix) != base {
		return "", "", errJournalName
	}
	root, err := canonicalDirectory(checkout)
	if err != nil {
		return "", "", fmt.Errorf("resolve checkout: %w", err)
	}
	parent, err := canonicalDirectory(filepath.Dir(destination))
	if err != nil {
		return "", "", fmt.Errorf("resolve journal directory: %w", err)
	}
	if err := checkOutside(ctx, root, parent); err != nil {
		return "", "", err
	}
	return root, filepath.Join(parent, base), nil
}

func canonicalDirectory(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(resolved)
}

func checkOutside(ctx context.Context, root, parent string) error {
	checkout, err := directory(root)
	if err != nil {
		return fmt.Errorf("stat checkout: %w", err)
	}
	for path := parent; ; path = filepath.Dir(path) {
		if err := ctx.Err(); err != nil {
			return err
		}
		ancestor, err := directory(path)
		if err != nil {
			return fmt.Errorf("stat journal ancestor: %w", err)
		}
		if os.SameFile(checkout, ancestor) {
			return errOutput
		}
		if filepath.Dir(path) == path {
			return nil
		}
	}
}

func directory(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errDirectory
	}
	return info, nil
}
