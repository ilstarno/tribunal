// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

import "time"

type Input struct {
	Subject  Subject
	Policy   Policy
	At       time.Time
	Receipts []Receipt
}
