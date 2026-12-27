// Project: Tribunal contributors
// Author: Indrit Zeqiri

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunPreservesExistingArchiveAndRemovesFailedOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(outputDir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"out/tribunal", "LICENSE", "README.md", "THIRD_PARTY_NOTICES"} {
		if err := os.WriteFile(name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"tribunal-pack", "linux-amd64"}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(outputDir, "tribunal-linux-amd64.tar.gz")
	first, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := run(args); err == nil {
		t.Fatal("overwrote existing artifact")
	}
	second, err := os.ReadFile(name)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("existing archive changed")
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove("README.md"); err != nil {
		t.Fatal(err)
	}
	if err := run(args); err == nil {
		t.Fatal("accepted incomplete bundle")
	}
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatalf("partial artifact remains: %v", err)
	}
}
