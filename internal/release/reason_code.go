// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

type ReasonCode uint8

const (
	NoReason ReasonCode = iota
	InvalidInput
	UnexpectedReceipt
	DuplicateReceipt
	MissingReceipt
	MisboundReceipt
	UnfreshReceipt
	IndeterminateReceipt
	ConfirmedDefect
)
