// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"time"

	"github.com/ilstarno/tribunal/internal/release"
)

const s3Producer = "tribunal-terraform-plan-s3-v1"

var errS3Binding = errors.New("Terraform plan does not match trusted release evidence")

// the caller must authenticate the binding independently of the plan
type TrustedS3Binding struct {
	Subject        release.Subject
	PolicyRevision string
	Address        string
	ObservedAt     time.Time
	Digest         [sha256.Size]byte
}

func S3ReleaseCheck(address string) release.Check {
	return release.Check{Name: controlID, Scope: address, Producer: s3Producer}
}

func CollectS3(ctx context.Context, expectation release.Input, binding TrustedS3Binding, in io.Reader) (release.Receipt, error) {
	check := S3ReleaseCheck(binding.Address)
	if !validAddress(binding.Address) || binding.Digest == ([sha256.Size]byte{}) ||
		!expectation.ExpectsEvidence(binding.Subject, binding.PolicyRevision, check, binding.ObservedAt) {
		return release.Receipt{}, errS3Binding
	}
	body, err := readPlanBytes(ctx, in)
	if err != nil {
		return release.Receipt{}, err
	}
	if sha256.Sum256(body) != binding.Digest {
		return release.Receipt{}, errS3Binding
	}
	p, err := decodePlan(body)
	if err != nil {
		return release.Receipt{}, err
	}
	state := release.EvidenceUnknown
	switch evaluateS3(p, binding.Address) {
	case violation:
		state = release.EvidenceDefect
	case satisfied:
		state = release.EvidenceSatisfied
	}
	return release.Receipt{Subject: binding.Subject, PolicyRevision: binding.PolicyRevision,
		Check: check, ObservedAt: binding.ObservedAt, State: state}, nil
}
