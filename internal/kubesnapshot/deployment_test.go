// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubesnapshot

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/kubeclient"
)

const (
	fixtureNamespace          = "fixture-namespace"
	fixtureName               = "fixture-deployment"
	fixtureSecret             = "fixture-private-environment-value"
	fixtureSelector           = `"selector":{"matchLabels":{"app":"fixture"}},`
	fixtureExpressionSelector = `"selector":{"matchExpressions":[{"key":"app","operator":"Exists"}]},`
	fixtureContainer          = `"containers":[{"name":"worker","image":"fixture-image","env":[{"name":"PRIVATE","value":"` + fixtureSecret + `"}]}]`
	fixturePrefix             = `{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"name":"` + fixtureName + `","namespace":"` + fixtureNamespace + `"},"spec":{` + fixtureSelector + `"template":{"metadata":{"labels":{"app":"fixture"}},"spec":{` + fixtureContainer
	fixtureSuffix             = `}}}}`
	fixtureDefault            = fixturePrefix + fixtureSuffix
	fixtureFalse              = fixturePrefix + `,"hostNetwork":false` + fixtureSuffix
	fixtureTrue               = fixturePrefix + `,"hostNetwork":true` + fixtureSuffix
)

func TestDeploymentHostNetworkEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		status    status
		basis     basis
	}{
		{"omitted", fixtureDefault, satisfied, apiDefault},
		{"explicit false", fixtureFalse, satisfied, explicit},
		{"explicit true", fixtureTrue, violation, explicit},
		{"expression selector", strings.Replace(fixtureFalse, fixtureSelector, fixtureExpressionSelector, 1), satisfied, explicit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := WriteDeploymentHostNetwork(t.Context(), fixtureNamespace, fixtureName, strings.NewReader(tc.raw), &out); err != nil {
				t.Fatal(err)
			}
			var got networkReport
			if json.Unmarshal(out.Bytes(), &got) != nil || got != (networkReport{reportVersion, networkControl, snapshotSource, tc.status, tc.basis}) {
				t.Fatal("incorrect template report")
			}
			for _, text := range []string{fixtureNamespace, fixtureName, fixtureSecret, "fixture-image"} {
				if strings.Contains(out.String(), text) {
					t.Fatal("private snapshot details escaped")
				}
			}
		})
	}
}

func TestRejectDeploymentEvidenceAtomically(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(fixtureDefault, old, new, 1) }
	for _, tc := range []struct{ name, raw string }{
		{"wrong api", replace("apps/v1", "apps/v2")},
		{"list", replace("Deployment", "DeploymentList")},
		{"wrong name", replace(fixtureName, "another-deployment")},
		{"wrong namespace", replace(fixtureNamespace, "another-namespace")},
		{"absent selector", replace(fixtureSelector, "")},
		{"null spec", `{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"name":"` + fixtureName + `","namespace":"` + fixtureNamespace + `"},"spec":null}`},
		{"null template", replace(`"template":{`, `"template":null,"other":{`)},
		{"null pod spec", replace(`"spec":{`+fixtureContainer, `"spec":null,"other":{`+fixtureContainer)},
		{"null containers", replace(fixtureContainer, `"containers":null`)},
		{"no containers", replace(fixtureContainer, `"containers":[]`)},
		{"malformed containers", replace(fixtureContainer, `"containers":[{}]`)},
		{"duplicate container names", replace(fixtureContainer, `"containers":[{"name":"worker"},{"name":"worker"}]`)},
		{"null hostNetwork", fixturePrefix + `,"hostNetwork":null` + fixtureSuffix},
		{"misspelled hostNetwork", fixturePrefix + `,"HostNetwork":true` + fixtureSuffix},
		{"string hostNetwork", fixturePrefix + `,"hostNetwork":"false"` + fixtureSuffix},
		{"duplicate hostNetwork", fixturePrefix + `,"hostNetwork":true,"hostNetwork":false` + fixtureSuffix},
		{"duplicate ignored key", replace(fixtureSecret, fixtureSecret+`","value":"other`)},
		{"trailing JSON", fixtureDefault + `{}`},
		{"invalid utf8", replace(fixtureSecret, string([]byte{0xff}))},
		{"too large", fixtureDefault + strings.Repeat(" ", kubeclient.MaxSnapshotBytes)},
		{"too deep", fixturePrefix + `,"other":` + strings.Repeat("[", kubeclient.MaxSnapshotDepth) + "null" + strings.Repeat("]", kubeclient.MaxSnapshotDepth) + fixtureSuffix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := WriteDeploymentHostNetwork(t.Context(), fixtureNamespace, fixtureName, strings.NewReader(tc.raw), &out)
			if !errors.Is(err, kubeclient.ErrSnapshot) || out.Len() != 0 || strings.Contains(err.Error(), fixtureSecret) {
				t.Fatal("invalid snapshot accepted or private data emitted")
			}
		})
	}
}

func TestDeploymentAcceptsExactSizeBound(t *testing.T) {
	raw := fixtureFalse + strings.Repeat(" ", kubeclient.MaxSnapshotBytes-len(fixtureFalse))
	var out bytes.Buffer
	if err := WriteDeploymentHostNetwork(t.Context(), fixtureNamespace, fixtureName, strings.NewReader(raw), &out); err != nil || out.Len() == 0 {
		t.Fatal("exact bound was rejected")
	}
}

func FuzzDeploymentSnapshot(f *testing.F) {
	f.Add(fixtureDefault)
	f.Add(fixtureTrue)
	f.Add(fixturePrefix + `,"hostNetwork":null` + fixtureSuffix)
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > kubeclient.MaxSnapshotBytes {
			return
		}
		var out bytes.Buffer
		err := WriteDeploymentHostNetwork(t.Context(), fixtureNamespace, fixtureName, strings.NewReader(raw), &out)
		if err != nil && out.Len() != 0 {
			t.Fatal("partial output from invalid snapshot")
		}
		if err == nil && len(raw)+2 <= kubeclient.MaxSnapshotBytes {
			out.Reset()
			if err := WriteDeploymentHostNetwork(t.Context(), fixtureNamespace, fixtureName, strings.NewReader(raw+`{}`), &out); err == nil || out.Len() != 0 {
				t.Fatal("trailing data accepted")
			}
		}
	})
}
