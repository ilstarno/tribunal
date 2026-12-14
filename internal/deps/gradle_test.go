// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestGradleLockInventory(t *testing.T) {
	input := "# synthetic Gradle lock\r\nexample.org:util:2.0-RC2=testRuntimeClasspath\r\n" +
		"example.org:util:1.4.Final=compileClasspath, runtimeClasspath\r\nempty=annotationProcessor"
	want := []Dependency{
		{Ecosystem: Maven, Name: "example.org:util", Version: "1.4.Final", Locator: "example.org:util:1.4.Final", Evidence: Resolved},
		{Ecosystem: Maven, Name: "example.org:util", Version: "2.0-RC2", Locator: "example.org:util:2.0-RC2", Evidence: Resolved},
	}
	rows, err := ReadGradle(strings.NewReader(input))
	if err != nil || !slices.Equal(rows, want) {
		t.Fatalf("got %v, %v; want %v", rows, err, want)
	}
	rows, err = ReadGradle(strings.NewReader("empty="))
	if err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("got %v, %v; want empty inventory", rows, err)
	}
}

func TestGradleLockRejectsInvalidData(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  error
	}{
		{"example.org:util:1.2\n", ErrGradleLock},
		{"example.org:util:latest.release=runtime\nempty=", ErrGradleLock},
		{"example.org:util:latest.milestone=runtime\nempty=", ErrGradleLock},
		{"# invalid\x00\nempty=", ErrGradleLock},
		{"# invalid\xff\nempty=", ErrGradleLock},
		{strings.Repeat("x", 256) + ":tool:1.0=runtime\nempty=", ErrGradleLock},
		{"example.org:util:[1,2)=runtime\nempty=", ErrGradleLock},
		{"example.org:util:1.2=runtime,runtime\nempty=", ErrGradleLock},
		{"example.org:util:1.2=runtime\nexample.org:util:1.2=test\nempty=", ErrGradleLock},
		{"example.org:util:1.2=runtime\nexample.org:util:2.0=runtime\nempty=", ErrGradleLock},
		{"example.org:util:1.2=runtime\nempty=runtime", ErrGradleLock},
		{"empty=test,test", ErrGradleLock},
		{"empty=\nexample.org:util:1.2=runtime", ErrGradleLock},
		{strings.Repeat("x", gradleMaxLine+1), ErrGradleLimit},
		{strings.Repeat(" ", gradleMaxBytes+1), ErrGradleLimit},
	} {
		rows, err := ReadGradle(strings.NewReader(tc.input))
		if rows != nil || !errors.Is(err, tc.want) {
			t.Fatalf("got %v, %v; want %v", rows, err, tc.want)
		}
	}
}
