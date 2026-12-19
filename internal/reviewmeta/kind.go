// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

type Kind string

const (
	Identifier         Kind = "identifier"
	NonnegativeInteger Kind = "nonnegative-integer"
	Enum               Kind = "enum"
	Text               Kind = "text"
	Boolean            Kind = "boolean"
	UTCTimestamp       Kind = "utc-timestamp"
	Digest             Kind = "digest"
)

func (k Kind) valid() bool {
	switch k {
	case Identifier, NonnegativeInteger, Enum, Text, Boolean, UTCTimestamp, Digest:
		return true
	default:
		return false
	}
}
