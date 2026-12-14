// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "bytes"

const maxReportBytes = 16 << 20

type reportBuffer struct{ bytes.Buffer }

func (b *reportBuffer) Write(data []byte) (int, error) {
	if len(data) > maxReportBytes-b.Len() {
		return 0, errLimits
	}
	return b.Buffer.Write(data)
}
