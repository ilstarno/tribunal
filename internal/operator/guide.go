// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

import (
	_ "embed"
	"io"
)

//go:embed operating.md
var guide string

func Guide(out io.Writer) error {
	_, err := io.WriteString(out, guide)
	return err
}
