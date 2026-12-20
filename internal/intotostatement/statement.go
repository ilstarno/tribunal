// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

import "encoding/json/jsontext"

type Statement struct {
	SubjectCount  int
	PredicateType string
	Predicate     jsontext.Value
}
