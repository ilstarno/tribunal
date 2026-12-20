// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"fmt"
	"io"
)

const (
	tapHeader         = "TAP version 14\n1..1\n"
	tapPass           = "ok"
	tapFail           = "not ok"
	tapAssertionIndex = 1
	tapAssertionLine  = "%s%s %d - %s\n"
)

func WriteTAP(out io.Writer, assertion CandidateAssertion) error {
	status := tapPass
	if assertion.exceeded() {
		status = tapFail
	}
	payload := fmt.Sprintf(tapAssertionLine, tapHeader, status, tapAssertionIndex, candidateAssertionName)
	written, err := io.WriteString(out, payload)
	if err == nil && written != len(payload) {
		return io.ErrShortWrite
	}
	return err
}
