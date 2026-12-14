// Project: Tribunal contributors
// Author: Indrit Zeqiri

package main

import (
	"context"
	"os"

	"github.com/ilstarno/tribunal/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
