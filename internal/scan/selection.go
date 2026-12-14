// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxSelectionBytes  = 1 << 20
	selectionSeparator = "/"
)

var (
	ErrSelection      = errors.New("invalid file selection")
	ErrSelectionLimit = errors.New("file selection exceeds scan limits")
)

func ReadSelection(in io.Reader) ([]string, error) {
	raw, err := io.ReadAll(io.LimitReader(in, maxSelectionBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read file selection: %w", err)
	}
	if len(raw) > maxSelectionBytes {
		return nil, ErrSelectionLimit
	}
	var paths []string
	if err := json.Unmarshal(raw, &paths); err != nil || paths == nil {
		return nil, ErrSelection
	}
	if len(paths) > maxCheckoutFiles {
		return nil, ErrSelectionLimit
	}
	for i, name := range paths {
		if !platform.ValidPath(name) {
			return nil, fmt.Errorf("%w: entry %d", ErrSelection, i+1)
		}
		if strings.Count(name, selectionSeparator) > maxDepth {
			return nil, fmt.Errorf("%w: entry %d", ErrSelectionLimit, i+1)
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths), nil
}
