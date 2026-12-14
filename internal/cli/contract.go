// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

type contract struct {
	Version   int         `json:"version"`
	Commands  []operation `json:"commands"`
	ExitCodes exitCodes   `json:"exit_codes"`
}
