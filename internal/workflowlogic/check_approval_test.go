// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	requestA  = `{"sequence":1,"event":"requested","actor_id":"synthetic-a"}`
	requestNA = `{"sequence":1,"event":"requested","actor_id":null}`
	approveA  = `{"sequence":2,"event":"approved","actor_id":"synthetic-a"}`
	approveB  = `{"sequence":2,"event":"approved","actor_id":"synthetic-b"}`
	approveNA = `{"sequence":2,"event":"approved"}`
)

func suppliedApprovalTrace(h history, events ...string) string {
	return fmt.Sprintf(`{"version":1,"history":%q,"events":[%s]}`, h, strings.Join(events, ","))
}

func TestApprovalTraceOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		history  history
		events   []string
		want     outcome
		total    int
		compared int
		shared   int
		first    uint32
	}{
		{"one shared label", completeHistory, []string{requestA, approveA}, violation, 1, 1, 1, 2},
		{"distinct label", completeHistory, []string{requestA, approveB}, satisfied, 1, 1, 0, 0},
		{"partial shared label", partialHistory, []string{requestA, approveA}, violation, 1, 1, 1, 2},
		{"partial distinct label", partialHistory, []string{requestA, approveB}, inconclusive, 1, 1, 0, 0},
		{"unknown requester", completeHistory, []string{requestNA, approveA}, inconclusive, 1, 0, 0, 0},
		{"unknown approver", completeHistory, []string{requestA, approveNA}, inconclusive, 1, 0, 0, 0},
		{"request never observed", partialHistory, []string{approveA}, inconclusive, 1, 0, 0, 0},
		{"approval before request", completeHistory, []string{`{"sequence":1,"event":"approved","actor_id":"synthetic-a"}`, `{"sequence":2,"event":"requested","actor_id":"synthetic-a"}`}, inconclusive, 1, 0, 0, 0},
		{"no approval", completeHistory, []string{requestA}, notObserved, 0, 0, 0, 0},
		{"no observations", partialHistory, nil, notObserved, 0, 0, 0, 0},
		{"case-sensitive exact labels", completeHistory, []string{requestA, `{"sequence":2,"event":"approved","actor_id":"Synthetic-A"}`}, satisfied, 1, 1, 0, 0},
		{"gaps allowed for partial evidence", partialHistory, []string{requestA, `{"sequence":4294967295,"event":"approved","actor_id":"synthetic-a"}`}, violation, 1, 1, 1, 4294967295},
		{"later approvals do not erase failure", completeHistory, []string{requestA, approveA, `{"sequence":3,"event":"approved","actor_id":"synthetic-a"}`, `{"sequence":4,"event":"approved","actor_id":"synthetic-b"}`}, violation, 3, 3, 2, 2},
		{"mixed unknown and distinct approvals", completeHistory, []string{requestA, approveB, `{"sequence":3,"event":"approved","actor_id":null}`}, inconclusive, 2, 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckApprovalIndependence(t.Context(), strings.NewReader(suppliedApprovalTrace(tc.history, tc.events...)), &out)
			if err != nil {
				t.Fatal(err)
			}
			want := approvalReport{
				Version: schemaVersion, Evidence: evidenceKind, Rule: approvalIndependenceRule, History: tc.history,
				Outcome: tc.want, Approvals: tc.total, ComparedApprovals: tc.compared,
				SharedActorApprovals: tc.shared, FirstViolationSequence: tc.first,
			}
			var got approvalReport
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil || got != want {
				t.Fatalf("unexpected assessment: %+v; wanted %+v (%v)", got, want, err)
			}
			if bytes.Contains(out.Bytes(), []byte("synthetic-")) {
				t.Fatal("report contains actor label")
			}
		})
	}
}

func TestApprovalTraceRejectsInvalid(t *testing.T) {
	tooMany := make([]string, maxEvents+1)
	for i := range tooMany {
		tooMany[i] = approveA
	}
	known := suppliedApprovalTrace(completeHistory, requestA, approveA)
	for name, raw := range map[string]string{
		"second request after approval": suppliedApprovalTrace(completeHistory, requestA, approveA, `{"sequence":3,"event":"requested"}`),
		"hidden earlier request":        suppliedApprovalTrace(completeHistory, approveA),
		"duplicate sequence":            suppliedApprovalTrace(partialHistory, approveA, approveB),
		"descending sequence":           suppliedApprovalTrace(partialHistory, approveA, requestA),
		"zero sequence":                 suppliedApprovalTrace(partialHistory, `{"sequence":0,"event":"approved"}`),
		"complete gap":                  suppliedApprovalTrace(completeHistory, requestA, `{"sequence":3,"event":"approved"}`),
		"missing label cannot be blank": strings.Replace(known, "synthetic-a", "", 1),
		"whitespace label":              strings.Replace(known, "synthetic-a", "synthetic a", 1),
		"invalid UTF-8":                 strings.Replace(known, "synthetic-a", string([]byte{0xff}), 1),
		"unicode format control":        strings.Replace(known, "synthetic-a", `a\u202eb`, 1),
		"oversized label":               strings.Replace(known, "synthetic-a", strings.Repeat("x", 129), 1),
		"numeric actor":                 strings.Replace(known, `"synthetic-a"`, "5", 1),
		"unregistered event":            strings.Replace(known, "approved", "cancelled", 1),
		"unscoped event field":          strings.Replace(known, `"event":"approved"`, `"event":"approved","request_id":"other"`, 1),
		"duplicate actor member":        strings.Replace(known, `"actor_id":"synthetic-a"`, `"actor_id":"synthetic-a","actor_id":"synthetic-b"`, 1),
		"extra top-level member":        strings.Replace(known, `"version":1`, `"version":1,"roles_verified":true`, 1),
		"unknown version":               strings.Replace(known, `"version":1`, `"version":2`, 1),
		"unknown history":               strings.Replace(known, string(completeHistory), "unverified", 1),
		"oversized trace":               known + strings.Repeat(" ", maxInputBytes),
		"too many observations":         suppliedApprovalTrace(partialHistory, tooMany...),
		"trailing value":                known + "{}",
		"null events":                   `{"version":1,"history":"partial","events":null}`,
		"missing events":                `{"version":1,"history":"partial"}`,
		"null event":                    `{"version":1,"history":"partial","events":[null]}`,
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckApprovalIndependence(t.Context(), strings.NewReader(raw), &out)
			if !errors.Is(err, errApprovalTrace) || out.Len() != 0 {
				t.Fatalf("invalid input produced exit %v, output size %d", err, out.Len())
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := CheckApprovalIndependence(ctx, strings.NewReader(known), &out); !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("cancelled input produced exit %v, output size %d", err, out.Len())
	}
}

func FuzzApprovalTrace(f *testing.F) {
	f.Add(suppliedApprovalTrace(completeHistory, requestA, approveA))
	f.Add(suppliedApprovalTrace(completeHistory, requestA, approveB))
	f.Add(suppliedApprovalTrace(partialHistory, approveNA))
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		if err := CheckApprovalIndependence(t.Context(), strings.NewReader(raw), &out); err != nil {
			if out.Len() != 0 {
				t.Fatal("rejected trace emitted a report")
			}
			return
		}
		var got approvalReport
		if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
			got.Version != schemaVersion || got.Rule != approvalIndependenceRule || got.Evidence != evidenceKind ||
			got.Approvals < got.ComparedApprovals || got.ComparedApprovals < got.SharedActorApprovals ||
			got.SharedActorApprovals < 0 || (got.FirstViolationSequence == 0) != (got.SharedActorApprovals == 0) ||
			got.Outcome != got.verdict() {
			t.Fatalf("invalid assessment shape (%v)", err)
		}
	})
}
