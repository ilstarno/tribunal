// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lockyaml

type Kind uint8

const (
	Missing Kind = iota
	Scalar
	Mapping
	Sequence
)
