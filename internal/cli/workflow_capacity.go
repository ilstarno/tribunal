// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import "strconv"

const capacityBits = 64

func parseCapacityLimit(args []string) (uint64, bool) {
	if len(args) != commandAndValueArity {
		return 0, false
	}
	raw := args[1]
	limit, err := strconv.ParseUint(raw, decimalBase, capacityBits)
	return limit, err == nil && strconv.FormatUint(limit, decimalBase) == raw
}
