// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	proveCommand         = "prove-policy"
	finitePolicy         = `{"roles":["viewer","editor"],"actions":["read","change"],"required_allow":[{"role":"viewer","action":"read","relation":"same-tenant"}],"modeled_allow":[{"role":"viewer","action":"read","relation":"same-tenant"}]}`
	unexpectedPermission = `{"role":"viewer","action":"change","relation":"cross-tenant"}`
)

func TestPolicyProofChecksEveryModeledCase(t *testing.T) {
	got := runOK(t, []string{proveCommand}, finitePolicy)
	digest := sha256.Sum256([]byte(finitePolicy))
	for _, want := range []string{`"checked":8`, `"status":"proven-for-model"`, `"mismatches":[]`, hex.EncodeToString(digest[:])} {
		if !strings.Contains(got, want) {
			t.Fatal(got)
		}
	}
}

func TestPolicyMismatchNamesTheUnexpectedPermission(t *testing.T) {
	bad := strings.TrimSuffix(finitePolicy, "]}") + "," + unexpectedPermission + "]}"
	var out, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{proveCommand}, strings.NewReader(bad), &out, &stderr)
	if code != 3 || stderr.Len() != 0 || !strings.Contains(out.String(), `"relation":"cross-tenant","expected_allow":false,"modeled_allow":true`) || !strings.Contains(out.String(), `"status":"policy-mismatch"`) {
		t.Fatalf("code %d: %s %s", code, &out, &stderr)
	}
}

func TestPolicyRejectsUndeclaredRoles(t *testing.T) {
	invalid := strings.Replace(finitePolicy, `"role":"viewer"`, `"role":"outsider"`, 1)
	runRejected(t, []string{proveCommand}, invalid)
}
