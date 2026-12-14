package cli

import (
	"encoding/json/v2"
	"io"
)

const (
	protocolVersion = 1
	sourceArg       = "relative_path"
	checkoutArg     = "checkout"
	journalArg      = "journal"
)

func capabilities(out io.Writer) error {
	actions := []operation{
		{Name: discover, Input: noInput, Output: contractJSON},
		{Name: scanCheckout, Arguments: []string{checkoutArg}, Input: noInput, Output: docketJSON},
		{Name: scanGo, Arguments: []string{sourceArg}, Input: goSource, Output: docketJSON},
		{Name: verify, Arguments: []string{checkoutArg, journalArg}, Input: docketJSON, Output: reportJSON, Writes: []string{journalArg}},
		{Name: replay, Input: journalNDJSON, Output: reportJSON},
	}
	return json.MarshalWrite(out, contract{Version: protocolVersion, Commands: actions, ExitCodes: exitCodes{Success: success, Failure: failure, Usage: usage}})
}
