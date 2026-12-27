// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"testing"
)

func FuzzLogicBundle(f *testing.F) {
	f.Add([]byte(`{"version":1,"cases":[]}`))
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-10","trace":{"version":1,"history":"partial","events":[]}}]}`))
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-08","max_units":"10","trace":{"version":1,"history":"partial","observations":[]}}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var out bytes.Buffer
		if err := WriteBundle(t.Context(), bytes.NewReader(data), &out); err != nil && out.Len() != 0 {
			t.Fatal("partial malformed-input output")
		}
	})
}
