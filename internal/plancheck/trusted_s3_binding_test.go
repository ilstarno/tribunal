// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ilstarno/tribunal/internal/release"
)

const (
	bindingAddress = "aws_s3_bucket_public_access_block.release"
	bindingRepo    = "example/repo"
	bindingPolicy  = "cloud-controls-v1"
	firstRevision  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	nextRevision   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	goodPlan       = `{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"aws_s3_bucket_public_access_block.release","mode":"managed","type":"aws_s3_bucket_public_access_block","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"block_public_acls":true,"block_public_policy":true,"ignore_public_acls":true,"restrict_public_buckets":true},"after_unknown":{}}}]}`
)

func TestS3ReleaseFlow(t *testing.T) {
	at := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	bad := strings.Replace(goodPlan, `"block_public_acls":true`, `"block_public_acls":false`, 1)
	unknown := strings.Replace(goodPlan, `"after_unknown":{}`, `"after_unknown":{"block_public_acls":true}`, 1)
	for _, tc := range []struct {
		name, revision, body string
		offset               time.Duration
		want                 release.Outcome
	}{
		{"defect", firstRevision, bad, 0, release.HoldForFix},
		{"unknown", firstRevision, unknown, 0, release.HoldForEvidence},
		{"corrected", nextRevision, goodPlan, time.Minute, release.Pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, binding := bindingFixture(tc.revision, tc.body, at.Add(tc.offset))
			receipt, err := CollectS3(t.Context(), input, binding, strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			input.Receipts = []release.Receipt{receipt}
			if got := release.Evaluate(input).Outcome; got != tc.want {
				t.Fatalf("outcome %v, want %v", got, tc.want)
			}
		})
	}
}

func TestS3RejectsUnboundEvidence(t *testing.T) {
	at := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		modify func(*release.Input, *TrustedS3Binding)
		suffix string
	}{
		{"different revision", func(i *release.Input, _ *TrustedS3Binding) { i.Subject.Revision = nextRevision }, ""},
		{"different repository", func(_ *release.Input, b *TrustedS3Binding) { b.Subject.Repository += "x" }, ""},
		{"different policy", func(_ *release.Input, b *TrustedS3Binding) { b.PolicyRevision += "x" }, ""},
		{"different address", func(_ *release.Input, b *TrustedS3Binding) { b.Address += "x" }, ""},
		{"different producer", func(i *release.Input, _ *TrustedS3Binding) { i.Policy.Required[0].Producer += "x" }, ""},
		{"stale", func(_ *release.Input, b *TrustedS3Binding) { b.ObservedAt = at.Add(-time.Hour) }, ""},
		{"future", func(_ *release.Input, b *TrustedS3Binding) { b.ObservedAt = at.Add(time.Nanosecond) }, ""},
		{"empty digest", func(_ *release.Input, b *TrustedS3Binding) { b.Digest = [sha256.Size]byte{} }, ""},
		{"different bytes", func(*release.Input, *TrustedS3Binding) {}, " "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, binding := bindingFixture(firstRevision, goodPlan, at)
			tc.modify(&input, &binding)
			receipt, err := CollectS3(t.Context(), input, binding, strings.NewReader(goodPlan+tc.suffix))
			if !errors.Is(err, errS3Binding) || receipt != (release.Receipt{}) || release.Evaluate(input).Outcome != release.HoldForEvidence {
				t.Fatalf("unbound evidence was not rejected: %v, %v", receipt, err)
			}
		})
	}
}

func TestS3RejectsBoundMalformedPlan(t *testing.T) {
	const body = `{"private":"never print this"} trailing`
	at := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	input, binding := bindingFixture(firstRevision, body, at)
	got, err := CollectS3(t.Context(), input, binding, strings.NewReader(body))
	if !errors.Is(err, errInvalidPlan) || got != (release.Receipt{}) {
		t.Fatalf("invalid bound plan accepted: %v, %v", got, err)
	}
}

func bindingFixture(revision, body string, at time.Time) (release.Input, TrustedS3Binding) {
	subject := release.Subject{Repository: bindingRepo, Revision: revision}
	input := release.Input{Subject: subject, At: at, Policy: release.Policy{Revision: bindingPolicy, MaxAge: time.Hour, Required: []release.Check{S3ReleaseCheck(bindingAddress)}}}
	return input, TrustedS3Binding{Subject: subject, PolicyRevision: bindingPolicy, Address: bindingAddress, ObservedAt: at, Digest: sha256.Sum256([]byte(body))}
}
