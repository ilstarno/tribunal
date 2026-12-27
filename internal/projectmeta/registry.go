// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"io"
	"iter"
)

type Writer func(context.Context, io.Reader, io.Writer) error

func formats() iter.Seq2[Format, Writer] {
	return func(yield func(Format, Writer) bool) {
		for _, registration := range [...]struct {
			format Format
			write  Writer
		}{
			{NPM, WriteNPM},
			{SalesforceDX, WriteSalesforceDX},
			{APACK, WriteAPACK},
			{Angular, WriteAngular},
			{Composer, WriteComposer},
			{DotnetGlobal, WriteDotnet},
			{GoModule, WriteGoModule},
			{MavenPOM, WriteMaven},
			{MSBuild, WriteMSBuild},
			{Cargo, WriteCargo},
			{PyProject, WritePyProject},
		} {
			if !yield(registration.format, registration.write) {
				return
			}
		}
	}
}

func Lookup(format Format) (Writer, bool) {
	for registered, write := range formats() {
		if format == registered {
			return write, true
		}
	}
	return nil, false
}

func Formats() iter.Seq[string] {
	return func(yield func(string) bool) {
		for format := range formats() {
			if !yield(string(format)) {
				return
			}
		}
	}
}
