// Project: Tribunal contributors
// Author: Indrit Zeqiri

package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

func fixture(target Target, stamp time.Time, mode fs.FileMode) fstest.MapFS {
	files := fstest.MapFS{}
	for _, m := range members(target) {
		files[m.source] = &fstest.MapFile{Data: []byte(m.name), Mode: mode, ModTime: stamp}
	}
	return files
}

func TestWriteDeterministicArchive(t *testing.T) {
	for _, target := range []Target{linuxAMD64, linuxARM64, macosAMD64, macosARM64, windowsAMD64, windowsARM64} {
		t.Run(string(target), func(t *testing.T) {
			var first, second bytes.Buffer
			if err := Write(fixture(target, time.Unix(17, 0), 0600), &first, target); err != nil {
				t.Fatal(err)
			}
			if err := Write(fixture(target, time.Unix(99, 0), 0755), &second, target); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first.Bytes(), second.Bytes()) {
				t.Fatal("archive bytes depend on source metadata")
			}
			checkArchive(t, first.Bytes(), target)
		})
	}
}

func checkArchive(t *testing.T, contents []byte, target Target) {
	t.Helper()
	compressed, err := gzip.NewReader(bytes.NewReader(contents))
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	for _, m := range members(target) {
		header, err := archive.Next()
		if err != nil {
			t.Fatal(err)
		}
		if header.Name != m.name || header.Mode != m.mode || header.Typeflag != tar.TypeReg || header.Uid != 0 || header.Gid != 0 || !header.ModTime.Equal(time.Unix(0, 0)) {
			t.Fatalf("unexpected member metadata: %+v", header)
		}
		data, err := io.ReadAll(archive)
		if err != nil || string(data) != m.name {
			t.Fatalf("member %s differs: %v", m.name, err)
		}
	}
	if _, err := archive.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("unexpected archive tail: %v", err)
	}
	if _, err := io.Copy(io.Discard, compressed); err != nil {
		t.Fatal(err)
	}
}

func TestWriteRejectsInvalidMember(t *testing.T) {
	for _, mutate := range []func(fstest.MapFS){
		func(files fstest.MapFS) { delete(files, licenseName) },
		func(files fstest.MapFS) { files[readmeName] = &fstest.MapFile{Mode: fs.ModeDir} },
		func(files fstest.MapFS) { files[noticesName] = &fstest.MapFile{Data: make([]byte, maxDocumentBytes+1)} },
		func(files fstest.MapFS) { files[licenseName] = &fstest.MapFile{} },
	} {
		files := fixture(linuxAMD64, time.Time{}, 0644)
		mutate(files)
		if err := Write(files, io.Discard, linuxAMD64); err == nil {
			t.Fatal("accepted invalid member")
		}
	}
	var out bytes.Buffer
	if err := Write(nil, &out, Target("../invalid")); !errors.Is(err, errTarget) || out.Len() != 0 {
		t.Fatalf("invalid target: %v, wrote %d bytes", err, out.Len())
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWritePropagatesOutputFailure(t *testing.T) {
	if err := Write(fixture(linuxAMD64, time.Time{}, 0644), failedWriter{}, linuxAMD64); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("lost output failure: %v", err)
	}
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestWriteRejectsShortWrite(t *testing.T) {
	if err := Write(fixture(linuxAMD64, time.Time{}, 0644), shortWriter{}, linuxAMD64); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected short write, got %v", err)
	}
}
