// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sqlsyntax

type diagnostic struct {
	Line    uint32 `json:"line"`
	Column  uint32 `json:"byte_column"`
	Missing bool   `json:"missing_node"`
}
