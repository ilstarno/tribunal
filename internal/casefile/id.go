// Project: Tribunal contributors
// Author: Indrit Zeqiri

package casefile

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

const identityDomain = "tribunal.case\x00"

// an id identifies a rule location, not a checkout or the bytes checked
type ID string

func identity(rule, path string, line uint32) ID {
	frame := make([]byte, 0, len(identityDomain)+len(rule)+len(path)+4*4)
	frame = append(frame, identityDomain...)
	frame = binary.BigEndian.AppendUint32(frame, uint32(CurrentVersion))
	frame = appendField(frame, rule)
	frame = appendField(frame, path)
	frame = binary.BigEndian.AppendUint32(frame, line)
	sum := sha256.Sum256(frame)
	return ID(hex.EncodeToString(sum[:]))
}

func appendField(frame []byte, field string) []byte {
	frame = binary.BigEndian.AppendUint32(frame, uint32(len(field)))
	return append(frame, field...)
}
