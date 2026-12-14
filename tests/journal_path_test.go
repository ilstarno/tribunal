// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const (
	checkoutName         = "Checkout"
	checkoutAlias        = "CHECKOUT"
	nestedDirectory      = "nested"
	invalidJournalName   = "review."
	directoryPermissions = 0700
)

func TestCaseAliasCannotWriteInsideCheckout(t *testing.T) {
	parent := t.TempDir()
	checkout := filepath.Join(parent, checkoutName)
	alias := filepath.Join(parent, checkoutAlias)
	nested := filepath.Join(checkout, nestedDirectory)
	if err := os.MkdirAll(nested, directoryPermissions); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(alias); errors.Is(err, os.ErrNotExist) {
		t.Skip("case-sensitive volume")
	} else if err != nil {
		t.Fatal(err)
	}
	forbidden := filepath.Join(alias, nestedDirectory, exampleName)
	runRejected(t, []string{"verify", checkout, forbidden}, empty)
	if _, err := os.Stat(forbidden); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("journal write escaped validation: %v", err)
	}
}

func TestRejectsNonportableJournalName(t *testing.T) {
	runRejected(t, []string{"verify", t.TempDir(), filepath.Join(t.TempDir(), invalidJournalName)}, empty)
}

func TestAliasCannotWriteInsideCheckout(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, nestedDirectory)
	if err := os.Mkdir(inside, directoryPermissions); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), nestedDirectory)
	if err := os.Symlink(inside, alias); err != nil {
		t.Skip(err)
	}
	journal := filepath.Join(alias, exampleName)
	runRejected(t, []string{"verify", root, journal}, empty)
	if _, err := os.Stat(journal); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("journal unexpectedly created: %v", err)
	}
}
