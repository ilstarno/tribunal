// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

type operation struct {
	Name      command  `json:"name"`
	Arguments []string `json:"arguments"`
	Input     stream   `json:"stdin"`
	Output    stream   `json:"stdout"`
	Writes    []string `json:"writes"`
}
