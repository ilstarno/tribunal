// Project: Tribunal contributors
// Author: Indrit Zeqiri

package bundle

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"time"
)

const (
	outputDirectory    = "out"
	licenseName        = "LICENSE"
	readmeName         = "README.md"
	noticesName        = "THIRD_PARTY_NOTICES"
	executableMode     = 0755
	documentMode       = 0644
	maxExecutableBytes = 256 << 20
	maxDocumentBytes   = 2 << 20
)

var errMember = errors.New("invalid bundle member")

type member struct {
	name   string
	source string
	mode   int64
	limit  int64
}

func members(target Target) []member {
	bin := target.executable()
	return []member{
		{name: bin, source: path.Join(outputDirectory, bin), mode: executableMode, limit: maxExecutableBytes},
		{name: licenseName, source: licenseName, mode: documentMode, limit: maxDocumentBytes},
		{name: readmeName, source: readmeName, mode: documentMode, limit: maxDocumentBytes},
		{name: noticesName, source: noticesName, mode: documentMode, limit: maxDocumentBytes},
	}
}

func writeMember(root fs.FS, writer *tar.Writer, m member) error {
	file, err := root.Open(m.source)
	if err != nil {
		return fmt.Errorf("open %s: %w", m.name, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > m.limit {
		return fmt.Errorf("%w: %s", errMember, m.name)
	}
	// canonical metadata makes packaging independent of checkout timestamps and ownership
	header := &tar.Header{Name: m.name, Mode: m.mode, Size: info.Size(), Typeflag: tar.TypeReg, ModTime: time.Unix(0, 0).UTC(), Format: tar.FormatUSTAR}
	if err := writer.WriteHeader(header); err != nil {
		return err
	}
	n, err := io.Copy(writer, file)
	if err != nil {
		return err
	}
	if n != info.Size() {
		return io.ErrUnexpectedEOF
	}
	return nil
}
