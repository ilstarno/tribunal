// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

import "encoding/json/v2"

type choices []string

func (c *choices) UnmarshalJSON(data []byte) error {
	var selected []string
	if err := json.Unmarshal(data, &selected); err != nil {
		return err
	}
	if selected == nil {
		return errInput
	}
	*c = choices(selected)
	return nil
}
