// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

const (
	defaultFile                  = "AGENTS.md"
	claudeFile                   = "CLAUDE.md"
	claudeChoice                 = "claude"
	guidePermissions fs.FileMode = 0644
)

var errClient = errors.New("setup guide client must be claude or omitted")

func Setup(ctx context.Context, checkout, client string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	file := defaultFile
	switch client {
	case "":
	case claudeChoice:
		file = claudeFile
	default:
		return errClient
	}
	root, err := os.OpenRoot(checkout)
	if err != nil {
		return fmt.Errorf("setup: open checkout: %w", err)
	}
	defer root.Close()
	f, err := root.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, guidePermissions)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("setup: %s already exists; preserved. Use tribunal operator-guide to read the guide", file)
	}
	if err != nil {
		return fmt.Errorf("setup: create guide: %w", err)
	}
	_, writeErr := io.WriteString(f, guide)
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("setup: write guide: %w", err)
	}
	confirmation := file + "\n"
	written, err := io.WriteString(out, confirmation)
	if err == nil && written != len(confirmation) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return fmt.Errorf("setup: installed %s, but could not write confirmation: %w", file, err)
	}
	return nil
}
