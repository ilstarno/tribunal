// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import "github.com/ilstarno/tribunal/internal/document"

const (
	sqlInputFrame    frame = "sql-input"
	maxSQLInputFrame       = 6*document.MaxBytes + 4096
)

type sqlInput struct {
	Version int     `json:"version"`
	Kind    frame   `json:"kind"`
	Source  *string `json:"source"`
}
