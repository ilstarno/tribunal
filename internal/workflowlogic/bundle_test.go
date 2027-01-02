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
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-11","trace":{"version":1,"history":"partial","minimum":-1,"maximum":1,"observations":[]}}]}`))
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-16","trace":{"version":1,"history":"partial","observations":[{"sequence":1,"policy_recorded":false}]}}]}`))
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-06","trace":{"version":1,"history":"partial","observations":[{"sequence":2,"reference_value":-1,"applied_value":0}]}}]}`))
	f.Add([]byte(`{"version":1,"cases":[{"family":"BL-15","trace":{"version":1,"history":"partial","max_queue_depth":9,"max_wait_millis":10,"observations":[]}}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var out bytes.Buffer
		if err := WriteBundle(t.Context(), bytes.NewReader(data), &out); err != nil && out.Len() != 0 {
			t.Fatal("partial malformed-input output")
		}
	})
}
