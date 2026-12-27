// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestFrameReaderPreservesBufferedNextFrame(t *testing.T) {
	const first = "{\"field\":\"a\"}\n"
	const second = "{\"field\":\"b\"}\n"
	type value struct {
		Field string `json:"field"`
	}
	reader := bufio.NewReaderSize(strings.NewReader(first+second), 16)
	a, err := readFrame[value](reader, len(first))
	if err != nil || a.Field != "a" {
		t.Fatal(a, err)
	}
	b, err := readFrame[value](reader, len(second))
	if err != nil || b.Field != "b" {
		t.Fatal(b, err)
	}
}

func TestFrameReaderBounds(t *testing.T) {
	for _, raw := range []string{"{\"field\":1}", "{\"field\":1}\n", "{\"field\":1,\"field\":2}\n", "{\"unknown\":1}\n"} {
		type value struct {
			Field int `json:"field"`
		}
		limit := len(raw)
		if raw == "{\"field\":1}\n" {
			limit--
		}
		_, err := readFrame[value](bufio.NewReader(strings.NewReader(raw)), limit)
		if !errors.Is(err, ErrResponse) {
			t.Fatal("invalid frame accepted")
		}
	}
}

func FuzzConsultationFrame(f *testing.F) {
	for _, seed := range []string{`{"field":"value"}` + "\n", `{"field":"x","field":"y"}` + "\n", `{"field":"hello"}`} {
		f.Add(seed)
	}
	type input struct {
		Field string `json:"field"`
	}
	f.Fuzz(func(t *testing.T, raw string) {
		_, err := readFrame[input](bufio.NewReader(strings.NewReader(raw)), maxLineBytes)
		if err == nil && !strings.Contains(raw, "\n") {
			t.Fatal("unterminated frame accepted")
		}
	})
}
