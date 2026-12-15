// Project: Tribunal contributors
// Author: Indrit Zeqiri

package casefile

import "github.com/ilstarno/tribunal/internal/platform"

type Case struct {
	Version Version `json:"version"`
	ID      ID      `json:"id"`
	Rule    string  `json:"rule"`
	Path    string  `json:"path"`
	Line    uint32  `json:"line"`
}

func New(rule, path string, line uint32) (Case, error) {
	if !platform.ValidRule(rule) || !platform.ValidCoordinatePath(path) || line == 0 {
		return Case{}, ErrInvalidFinding
	}
	return Case{
		Version: CurrentVersion,
		ID:      identity(rule, path, line),
		Rule:    rule,
		Path:    path,
		Line:    line,
	}, nil
}

func (c Case) Validate() error {
	if c.Version != CurrentVersion {
		return ErrUnsupportedVersion
	}
	expected, err := New(c.Rule, c.Path, c.Line)
	if err != nil {
		return err
	}
	if c.ID != expected.ID {
		return ErrIdentityMismatch
	}
	return nil
}
