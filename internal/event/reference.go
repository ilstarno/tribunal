// Project: Tribunal contributors
// Author: Indrit Zeqiri

package event

type Reference string

const (
	Unchecked   Reference = "unchecked"
	Present     Reference = "file-present"
	Unavailable Reference = "file-unavailable"
)
