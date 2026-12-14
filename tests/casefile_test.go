// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/ilstarno/tribunal/internal/casefile"
)

const (
	caseRule = "go.security.example"
	casePath = "internal/example.go"
	caseLine = 42
	caseJSON = `{"version":1,"id":"9ada5ea5b6aa83611d3ca1b0350106a69e01b91267c00e65efd4ec557618f8b4","rule":"go.security.example","path":"internal/example.go","line":42}`
)

func TestCaseIdentity(t *testing.T) {
	first, err := casefile.New(caseRule, casePath, caseLine)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(first)
	if err != nil || string(encoded) != caseJSON {
		t.Fatalf("got %s, error %v", encoded, err)
	}
	var decoded casefile.Case
	if err := json.Unmarshal(encoded, &decoded, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if decoded != first || decoded.Validate() != nil {
		t.Fatalf("unexpected round trip: %+v", decoded)
	}

	for _, candidate := range [...]struct {
		rule string
		path string
		line uint32
	}{
		{"go.security.different", casePath, caseLine},
		{caseRule, "internal/other.go", caseLine},
		{caseRule, casePath, caseLine + 1},
	} {
		other, err := casefile.New(candidate.rule, candidate.path, candidate.line)
		if err != nil || other.ID == first.ID {
			t.Fatalf("case collision or error: %+v, %v", other, err)
		}
	}
}

func TestCaseValidation(t *testing.T) {
	first, err := casefile.New(caseRule, casePath, caseLine)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range [...]struct {
		name string
		edit func(*casefile.Case)
		want error
	}{
		{"changed location", func(c *casefile.Case) { c.Line++ }, casefile.ErrIdentityMismatch},
		{"forged identity", func(c *casefile.Case) { c.ID = "arbitrary" }, casefile.ErrIdentityMismatch},
		{"unknown version", func(c *casefile.Case) { c.Version++ }, casefile.ErrUnsupportedVersion},
		{"invalid line", func(c *casefile.Case) { c.Line = 0 }, casefile.ErrInvalidFinding},
		{"traversing path", func(c *casefile.Case) { c.Path = "../example.go" }, casefile.ErrInvalidFinding},
		{"invalid rule", func(c *casefile.Case) { c.Rule = "malformed rule" }, casefile.ErrInvalidFinding},
	} {
		t.Run(candidate.name, func(t *testing.T) {
			modified := first
			candidate.edit(&modified)
			if err := modified.Validate(); !errors.Is(err, candidate.want) {
				t.Fatalf("got %v, want %v", err, candidate.want)
			}
		})
	}
}
