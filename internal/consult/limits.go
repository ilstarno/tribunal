// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"github.com/ilstarno/tribunal/internal/document"
	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const (
	maxInputEnvelopeBytes       = 4096
	maxJSONEscapedByteExpansion = 6
	maxSQLInputFrame            = maxJSONEscapedByteExpansion*document.MaxBytes + maxInputEnvelopeBytes
	maxLogicInputFrame          = workflowlogic.MaxBundleBytes + maxInputEnvelopeBytes
)
