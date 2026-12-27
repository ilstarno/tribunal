// Project: Tribunal contributors
// Author: Indrit Zeqiri

package bundle

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
)

func Write(root fs.FS, output io.Writer, target Target) error {
	if _, err := ParseTarget(string(target)); err != nil {
		return err
	}
	compressed := gzip.NewWriter(checkedWriter{output})
	archive := tar.NewWriter(compressed)
	var err error
	for _, m := range members(target) {
		if err = writeMember(root, archive, m); err != nil {
			break
		}
	}
	return errors.Join(err, archive.Close(), compressed.Close())
}

type checkedWriter struct{ destination io.Writer }

func (w checkedWriter) Write(data []byte) (int, error) {
	written, err := w.destination.Write(data)
	if err == nil && written != len(data) {
		return written, io.ErrShortWrite
	}
	return written, err
}
