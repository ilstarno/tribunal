// Project: Tribunal contributors
// Author: Indrit Zeqiri

package publicaccess

type Flag uint8

const (
	Unknown Flag = iota
	Enabled
	Disabled
)

func Observe(value *bool) Flag {
	if value == nil {
		return Unknown
	}
	if *value {
		return Enabled
	}
	return Disabled
}
