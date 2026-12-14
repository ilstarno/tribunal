// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/ilstarno/tribunal/internal/event"
)

const (
	sealedVersion = 2
	digestDomain  = "tribunal.journal.v2\x00"
	maxJSONDepth  = 4
)

type checkpointDigest [sha256.Size]byte

type envelope struct {
	Version    int            `json:"version"`
	Checkpoint jsontext.Value `json:"checkpoint"`
	Digest     string         `json:"digest"`
}

type replayChain struct {
	version        int
	previousDigest checkpointDigest
}

func seal(checkpoint event.Checkpoint, previous checkpointDigest) ([]byte, checkpointDigest, error) {
	payload, err := json.Marshal(checkpoint)
	if err != nil {
		return nil, checkpointDigest{}, err
	}
	next := digestCheckpoint(previous, payload)
	record, err := json.Marshal(envelope{
		Version: sealedVersion, Checkpoint: jsontext.Value(payload), Digest: hex.EncodeToString(next[:]),
	})
	return record, next, err
}

func digestCheckpoint(previous checkpointDigest, payload []byte) checkpointDigest {
	hash := sha256.New()
	hash.Write([]byte(digestDomain))
	hash.Write(previous[:])
	hash.Write(payload)
	var next checkpointDigest
	hash.Sum(next[:0])
	return next
}

func (c *replayChain) payload(line []byte) ([]byte, error) {
	if !boundedDepth(line) {
		return nil, ErrJournal
	}
	var header struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(line, &header); err != nil {
		return nil, ErrJournal
	}
	if c.version != 0 && c.version != header.Version {
		return nil, ErrJournal
	}
	c.version = header.Version
	switch header.Version {
	case event.JournalVersion:
		return line, nil
	case sealedVersion:
		return c.verify(line)
	default:
		return nil, ErrJournal
	}
}

func (c *replayChain) verify(line []byte) ([]byte, error) {
	var record envelope
	if err := json.Unmarshal(line, &record, json.RejectUnknownMembers(true)); err != nil {
		return nil, ErrJournal
	}
	next := digestCheckpoint(c.previousDigest, record.Checkpoint)
	if record.Digest != hex.EncodeToString(next[:]) {
		return nil, ErrJournal
	}
	c.previousDigest = next
	return record.Checkpoint, nil
}

func boundedDepth(line []byte) bool {
	depth := 0
	quoted, escaped := false, false
	for _, char := range line {
		if quoted {
			switch {
			case escaped:
				escaped = false
			case char == '\\':
				escaped = true
			case char == '"':
				quoted = false
			}
			continue
		}
		switch char {
		case '"':
			quoted = true
		case '{', '[':
			depth++
			if depth > maxJSONDepth {
				return false
			}
		case '}', ']':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0 && !quoted
}
