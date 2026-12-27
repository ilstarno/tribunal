// Project: Tribunal contributors
// Author: Indrit Zeqiri

package kubeclient

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const (
	testNamespace      = "fixture-namespace"
	testName           = "fixture-deployment"
	testOtherName      = "other-deployment"
	testOtherNamespace = "other-namespace"
	testContainerCount = 2
	testPrefix         = `{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"namespace":"fixture-namespace","name":"fixture-deployment"},"spec":{"selector":{"matchLabels":{"app":"fixture"}},"template":{"spec":{"containers":[{"name":"primary","image":"fixture-image"},{"name":"secondary","env":[{"name":"PRIVATE","value":"fixture-private"}]}]`
	testSuffix         = `}}}}`
	testOmitted        = testPrefix + testSuffix
	testExplicitFalse  = testPrefix + `,"hostNetwork":false` + testSuffix
	testExplicitTrue   = testPrefix + `,"hostNetwork":true` + testSuffix
	testMalformed      = testPrefix + `,"hostNetwork":null` + testSuffix
)

func TestSnapshotClientProjection(t *testing.T) {
	scope, err := NewDeploymentScope(testNamespace, testName)
	if err != nil {
		t.Fatal(err)
	}
	if scope.Namespace() != testNamespace || scope.Name() != testName {
		t.Fatal("unexpected scope")
	}
	for _, tc := range []struct {
		raw         string
		hostNetwork BooleanDeclaration
	}{
		{testOmitted, Omitted},
		{testExplicitFalse, ExplicitFalse},
		{testExplicitTrue, ExplicitTrue},
	} {
		client, err := NewSnapshotClient(t.Context(), scope, strings.NewReader(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		first, err := client.GetDeployment(t.Context(), scope)
		if err != nil || first.ContainerCount() != testContainerCount || first.HostNetwork() != tc.hostNetwork {
			t.Fatal("unexpected deployment declaration")
		}
		second, err := client.GetDeployment(t.Context(), scope)
		if err != nil || first != second {
			t.Fatal("snapshot projection is not stable")
		}
	}
}

func TestSnapshotClientRejectsUnboundResource(t *testing.T) {
	scope, _ := NewDeploymentScope(testNamespace, testName)
	otherName, _ := NewDeploymentScope(testNamespace, testOtherName)
	otherNamespace, _ := NewDeploymentScope(testOtherNamespace, testName)
	client, err := NewSnapshotClient(t.Context(), scope, strings.NewReader(testOmitted))
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []DeploymentScope{otherName, otherNamespace} {
		if _, err := NewSnapshotClient(t.Context(), other, strings.NewReader(testOmitted)); !errors.Is(err, ErrSnapshot) {
			t.Fatal("accepted unbound input")
		}
		if got, err := client.GetDeployment(t.Context(), other); !errors.Is(err, ErrSnapshot) || got != (Deployment{}) {
			t.Fatal("returned unbound deployment")
		}
	}
	if _, err := NewSnapshotClient(t.Context(), scope, strings.NewReader(testMalformed)); !errors.Is(err, ErrSnapshot) {
		t.Fatal("accepted invalid declaration")
	}
	if _, err := NewSnapshotClient(t.Context(), DeploymentScope{}, strings.NewReader(testOmitted)); !errors.Is(err, ErrScope) {
		t.Fatal("accepted invalid scope")
	}
	var zero SnapshotClient
	var absent *SnapshotClient
	for _, invalid := range []*SnapshotClient{&zero, absent} {
		if got, err := invalid.GetDeployment(t.Context(), scope); !errors.Is(err, ErrSnapshot) || got != (Deployment{}) {
			t.Fatal("accepted uninitialized client")
		}
	}
}

func TestSnapshotClientCancellation(t *testing.T) {
	scope, _ := NewDeploymentScope(testNamespace, testName)
	client, err := NewSnapshotClient(t.Context(), scope, strings.NewReader(testOmitted))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := NewSnapshotClient(ctx, scope, strings.NewReader(testOmitted)); !errors.Is(err, context.Canceled) {
		t.Fatal("initialization ignored cancellation")
	}
	if got, err := client.GetDeployment(ctx, scope); !errors.Is(err, context.Canceled) || got != (Deployment{}) {
		t.Fatal("get ignored cancellation")
	}
}
