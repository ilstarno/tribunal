// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"math"
	"testing"
)

func TestCapacityLimitArgument(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want uint64
		ok   bool
	}{
		{"0", 0, true}, {"5", 5, true}, {"18446744073709551615", math.MaxUint64, true},
		{"18446744073709551616", 0, false}, {"010", 0, false}, {"+1", 0, false},
		{"-1", 0, false}, {" 1", 0, false}, {"1 ", 0, false}, {"", 0, false},
		{"0x1", 0, false}, {"1.0", 0, false}, {"1e1", 0, false}, {"١", 0, false},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := parseCapacityLimit([]string{string(checkAllocationCapacity), tc.raw})
			if ok != tc.ok || (ok && got != tc.want) {
				t.Fatalf("unexpected capacity %d with valid=%t", got, ok)
			}
		})
	}
	for _, args := range [][]string{nil, {string(checkAllocationCapacity)}, {string(checkAllocationCapacity), "0", "extra"}} {
		if _, ok := parseCapacityLimit(args); ok {
			t.Fatalf("accepted invalid argument count %d", len(args))
		}
	}
}
