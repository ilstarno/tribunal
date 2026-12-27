// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"io"
	"runtime/pprof"
	"testing"
)

const goroutineLeakProfile = "goroutineleak"

func TestCoreWorkflowGoroutineLeaks(t *testing.T) {
	t.Run("consultation", TestConsultAcceptsOnlyBoundedMatchingProposals)
	t.Run("sql-consultation", TestSQLConsultationExchange)
	t.Run("logic-consultation", TestLogicConsultation)
	t.Run("journal", TestReviewAndReplay)
	profile := pprof.Lookup(goroutineLeakProfile)
	if profile == nil {
		t.Fatal("missing goroutine leak profile")
	}
	if err := profile.WriteTo(io.Discard, 0); err != nil {
		t.Fatal(err)
	}
	if leaks := profile.Count(); leaks != 0 {
		var detail bytes.Buffer
		if err := profile.WriteTo(&detail, 2); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("%d permanently blocked goroutines\n%s", leaks, detail.String())
	}
}
