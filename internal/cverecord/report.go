// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cverecord

type state string

const (
	published state = "PUBLISHED"
	rejected  state = "REJECTED"
)

func validState(value state) bool {
	return value == published || value == rejected
}

type report struct {
	Version       int     `json:"version"`
	DataVersion   string  `json:"data_version"`
	ID            string  `json:"cve_id"`
	DeclaredState state   `json:"declared_state"`
	Serial        *uint64 `json:"serial,omitempty"`
	Verification  string  `json:"verification"`
}
