// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import "io"

type reportWriter struct {
	destination io.Writer
}

func (w reportWriter) Write(data []byte) (int, error) {
	written, err := w.destination.Write(data)
	return checkWrite(written, len(data), err)
}

func (w reportWriter) WriteString(data string) (int, error) {
	written, err := io.WriteString(w.destination, data)
	return checkWrite(written, len(data), err)
}

func checkWrite(written, expected int, err error) (int, error) {
	if err == nil && written != expected {
		return written, io.ErrShortWrite
	}
	return written, err
}
