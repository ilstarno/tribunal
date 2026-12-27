// Project: Tribunal contributors
// Author: Indrit Zeqiri

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ilstarno/tribunal/internal/bundle"
)

const (
	argumentCount = 2
	outputDir     = "out"
	archiveMode   = 0644
)

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "tribunal-pack:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != argumentCount {
		return errors.New("usage: tribunal-pack TARGET")
	}
	target, err := bundle.ParseTarget(args[1])
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	name := filepath.Join(outputDir, target.Archive())
	output, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, archiveMode)
	if err != nil {
		return err
	}
	err = errors.Join(bundle.Write(root.FS(), output, target), output.Close())
	if err != nil {
		return errors.Join(err, root.Remove(name))
	}
	return nil
}
