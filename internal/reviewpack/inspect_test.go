// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"strings"
	"testing"
)

const (
	validRule       = "go.security.tls-verification-disabled"
	validAdvisory   = "CVE-2021-44228"
	validTitleScope = "<title>Private-title</title><scope>Private-scope</scope>"
	packOpen        = "<review-package-update id=\"test-package\" version=\"1\" revision=\"2\">"
	packClose       = "</review-package-update>"
)

func digest(body string) string {
	hash := sha256.Sum256([]byte(body))
	return hex.EncodeToString(hash[:])
}

func TestInspectIndependentPackage(t *testing.T) {
	body := packOpen + validTitleScope + "<rule ref=\"" + validRule + "\"/><advisory ref=\"" + validAdvisory + "\"/>" + packClose
	var out bytes.Buffer
	if err := Inspect(t.Context(), digest(body), strings.NewReader(body), &out); err != nil {
		t.Fatal(err)
	}
	var result report
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Activation != metadataOnly || result.Revision != 2 || result.PackageID != "test-package" || len(result.RuleReferences) != 1 || len(result.AdvisoryReferences) != 1 || result.Digest != digest(body) || strings.Contains(out.String(), "Private-") {
		t.Fatal("invalid package projection", err)
	}
	changed := strings.Replace(body, `revision="2"`, `revision="3"`, 1)
	out.Reset()
	if err := Inspect(t.Context(), digest(changed), strings.NewReader(changed), &out); err != nil {
		t.Fatal("independently revised package failed", err)
	}
}

func TestInspectRejectsUndeclaredOrAmbiguousContent(t *testing.T) {
	for _, body := range []string{
		packOpen + validTitleScope + "<rule ref=\"unknown.rule\"/>" + packClose,
		packOpen + validTitleScope + "<rule ref=\"" + validRule + "\"/><rule ref=\"" + validRule + "\"/>" + packClose,
		packOpen + validTitleScope + "<advisory ref=\"bad-id\"/>" + packClose,
		packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/><advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/><execute/>" + packClose,
		packOpen + validTitleScope + packClose,
		strings.Replace(packOpen, `revision="2"`, `revision="0"`, 1) + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		strings.Replace(packOpen, `revision="2"`, `revision="02"`, 1) + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		strings.Replace(packOpen, `version="1"`, `version="2"`, 1) + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		packOpen + "<title><unexpected/></title><scope>scope</scope><advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\">payload</advisory>" + packClose,
		"<!DOCTYPE review-package-update [<!ENTITY a SYSTEM \"file:///private\">]>" + packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		strings.Replace(packOpen, ">", ` xmlns="urn:unexpected">`, 1) + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose,
		strings.Repeat(" ", maxPackageBytes+1),
	} {
		var out bytes.Buffer
		if err := Inspect(t.Context(), digest(body), strings.NewReader(body), &out); err == nil || out.Len() != 0 {
			t.Fatal("invalid package accepted or partial output written")
		}
	}
}

func TestDigestAndCancellation(t *testing.T) {
	const body = packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose
	var out bytes.Buffer
	if err := Inspect(t.Context(), digest("different"), strings.NewReader(body), &out); err != ErrDigest || out.Len() != 0 {
		t.Fatal("digest mismatch accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Inspect(ctx, digest(body), strings.NewReader(body), &out); err != context.Canceled || out.Len() != 0 {
		t.Fatal("cancelled package returned output")
	}
}

func FuzzInspectReviewPackage(f *testing.F) {
	f.Add(packOpen + validTitleScope + "<advisory ref=\"" + validAdvisory + "\"/>" + packClose)
	f.Add(packOpen + "<unexpected/>" + packClose)
	f.Fuzz(func(t *testing.T, body string) {
		var out bytes.Buffer
		if err := Inspect(t.Context(), digest(body), strings.NewReader(body), &out); err != nil && out.Len() != 0 {
			t.Fatal("partial output")
		}
	})
}
