// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
)

func readFrame[T any](reader *bufio.Reader, limit int) (T, error) {
	var zero T
	var frame bytes.Buffer
	for {
		part, err := reader.ReadSlice(delimiter)
		if len(part) > limit-frame.Len() {
			return zero, ErrResponse
		}
		if err == nil && frame.Len() == 0 {
			return decodeFrame[T](part)
		}
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return zero, ErrResponse
		}
		frame.Write(part)
		if err == nil {
			return decodeFrame[T](frame.Bytes())
		}
		if frame.Len() == limit {
			return zero, ErrResponse
		}
	}
}

func decodeFrame[T any](raw []byte) (T, error) {
	var value T
	if err := json.Unmarshal(raw, &value, json.RejectUnknownMembers(true)); err != nil {
		var zero T
		return zero, ErrResponse
	}
	return value, nil
}

func writeFrame(out io.Writer, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode consultation frame: %w", err)
	}
	n, err := out.Write(append(raw, delimiter))
	if err != nil {
		return fmt.Errorf("write consultation frame: %w", err)
	}
	if n != len(raw)+1 {
		return io.ErrShortWrite
	}
	return nil
}
