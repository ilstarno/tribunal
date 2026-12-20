// Project: Tribunal contributors
// Author: Indrit Zeqiri

package nginxsnapshot

type tokenKind uint8

const (
	invalid tokenKind = iota
	eof
	word
	blockOpen
	blockClose
	statementEnd
)

type token struct {
	kind tokenKind
	text string
}
