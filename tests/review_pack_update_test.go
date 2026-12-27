// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestPublishedReviewPack(t *testing.T) {
	const file = "../packages/review/advisory-reference-v1.xml"
	const checksum = "../packages/review/advisory-reference-v1.sha256"
	body := read(t, file)
	hash := sha256.Sum256([]byte(body))
	digest := hex.EncodeToString(hash[:])
	if !strings.HasPrefix(read(t, checksum), digest+"  ") {
		t.Fatal("published digest mismatch")
	}
	raw := runOK(t, []string{inspectReviewPackageCommand, digest}, body)
	if !strings.Contains(raw, `"activation":"metadata-only"`) || !strings.Contains(raw, `"advisory_references":["CVE-2021-44228"]`) {
		t.Fatal(raw)
	}
	runRejected(t, []string{inspectReviewPackageCommand, digest}, body+" ")
}
