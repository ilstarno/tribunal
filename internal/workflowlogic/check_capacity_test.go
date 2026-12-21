// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

const (
	capacityFixtureLimit = 10
	usedZero             = `{"sequence":1,"used_units":0}`
	usedLimit            = `{"sequence":1,"used_units":10}`
	usedHigh             = `{"sequence":1,"used_units":11}`
	usedNull             = `{"sequence":1,"used_units":null}`
	usedOmit             = `{"sequence":1}`
)

func suppliedCapacityTrace(h history, observations ...string) string {
	return fmt.Sprintf(`{"version":1,"history":%q,"observations":[%s]}`, h, strings.Join(observations, ","))
}

func TestAllocationCapacityOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name            string
		limit           uint64
		history         history
		observations    []string
		want            outcome
		unknown, excess int
		first           uint32
	}{
		{"equality", capacityFixtureLimit, completeHistory, []string{usedLimit}, satisfied, 0, 0, 0},
		{"explicit zero", 0, completeHistory, []string{usedZero}, satisfied, 0, 0, 0},
		{"missing is not zero", 0, completeHistory, []string{usedOmit}, inconclusive, 1, 0, 0},
		{"null is not zero", 0, completeHistory, []string{usedNull}, inconclusive, 1, 0, 0},
		{"clear excess", capacityFixtureLimit, completeHistory, []string{usedHigh}, violation, 0, 1, 1},
		{"later recovery", capacityFixtureLimit, completeHistory, []string{usedHigh, `{"sequence":2,"used_units":9}`}, violation, 0, 1, 1},
		{"partial known excess after gap", capacityFixtureLimit, partialHistory, []string{usedNull, `{"sequence":7,"used_units":11}`}, violation, 1, 1, 7},
		{"partial below limit", capacityFixtureLimit, partialHistory, []string{usedZero}, inconclusive, 0, 0, 0},
		{"empty trace", capacityFixtureLimit, completeHistory, nil, notObserved, 0, 0, 0},
		{"empty partial", capacityFixtureLimit, partialHistory, nil, notObserved, 0, 0, 0},
		{"maximum equality", math.MaxUint64, completeHistory, []string{`{"sequence":1,"used_units":18446744073709551615}`}, satisfied, 0, 0, 0},
		{"maximum overage", math.MaxUint64 - 1, completeHistory, []string{`{"sequence":1,"used_units":18446744073709551615}`}, violation, 0, 1, 1},
		{"first of two excesses", capacityFixtureLimit, completeHistory, []string{usedLimit, `{"sequence":2,"used_units":33}`, `{"sequence":3,"used_units":48}`}, violation, 0, 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckAllocationCapacity(t.Context(), tc.limit, strings.NewReader(suppliedCapacityTrace(tc.history, tc.observations...)), &out)
			if err != nil {
				t.Fatal(err)
			}
			want := capacityReport{
				Version: schemaVersion, Evidence: evidenceKind, History: tc.history, Rule: capacityRule, MaxUnits: tc.limit,
				Observations: len(tc.observations), UnknownObservations: tc.unknown, OverLimitObservations: tc.excess,
				FirstViolationSequence: tc.first, Outcome: tc.want,
			}
			var got capacityReport
			if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil || got != want {
				t.Fatalf("got %+v, want %+v (%v)", got, want, err)
			}
			if bytes.Contains(out.Bytes(), []byte(`"used_units"`)) ||
				!bytes.Contains(out.Bytes(), fmt.Appendf(nil, `"max_units":"%d"`, tc.limit)) {
				t.Fatal("report must omit observations and preserve the exact selected limit")
			}
		})
	}
}

func TestAllocationCapacityRejectsInvalid(t *testing.T) {
	tooMany := make([]string, maxEvents+1)
	for i := range tooMany {
		tooMany[i] = usedLimit
	}
	known := suppliedCapacityTrace(completeHistory, usedLimit)
	for name, raw := range map[string]string{
		"complete does not start at one":    suppliedCapacityTrace(completeHistory, `{"sequence":2,"used_units":0}`),
		"complete with gap":                 suppliedCapacityTrace(completeHistory, usedLimit, `{"sequence":3,"used_units":0}`),
		"partial out of order":              suppliedCapacityTrace(partialHistory, `{"sequence":3,"used_units":0}`, usedLimit),
		"duplicate sequence":                suppliedCapacityTrace(partialHistory, usedHigh, usedHigh),
		"zero sequence":                     suppliedCapacityTrace(partialHistory, `{"sequence":0,"used_units":0}`),
		"missing sequence":                  suppliedCapacityTrace(partialHistory, `{"used_units":0}`),
		"sequence overflow":                 suppliedCapacityTrace(partialHistory, `{"sequence":4294967296,"used_units":0}`),
		"capacity declaration inside trace": strings.Replace(known, `"version":1`, `"version":1,"max_units":10`, 1),
		"per-event scope":                   suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":0,"pool":"other"}`),
		"negative total":                    suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":-1}`),
		"fractional total":                  suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":1.5}`),
		"exponent total":                    suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":1e1}`),
		"quoted total":                      suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":"10"}`),
		"total overflow":                    suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":18446744073709551616}`),
		"duplicate total field":             suppliedCapacityTrace(partialHistory, `{"sequence":1,"used_units":10,"used_units":11}`),
		"invalid version":                   strings.Replace(known, `"version":1`, `"version":2`, 1),
		"invalid history":                   strings.Replace(known, string(completeHistory), "sampled", 1),
		"trailing JSON":                     known + "{}",
		"oversized JSON":                    known + strings.Repeat(" ", maxInputBytes),
		"oversized observations":            suppliedCapacityTrace(partialHistory, tooMany...),
		"missing observations":              `{"version":1,"history":"partial"}`,
		"null observations":                 `{"version":1,"history":"partial","observations":null}`,
		"null observation":                  `{"version":1,"history":"partial","observations":[null]}`,
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := CheckAllocationCapacity(t.Context(), capacityFixtureLimit, strings.NewReader(raw), &out)
			if !errors.Is(err, errCapacityTrace) || out.Len() != 0 {
				t.Fatalf("invalid input produced error %v and %d output bytes", err, out.Len())
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := CheckAllocationCapacity(ctx, capacityFixtureLimit, strings.NewReader(known), &out); !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("cancelled input produced error %v and %d output bytes", err, out.Len())
	}
}

func FuzzAllocationCapacity(f *testing.F) {
	f.Add(uint64(capacityFixtureLimit), suppliedCapacityTrace(completeHistory, usedLimit))
	f.Add(uint64(capacityFixtureLimit), suppliedCapacityTrace(partialHistory, usedHigh))
	f.Add(uint64(0), suppliedCapacityTrace(partialHistory, usedNull))
	f.Fuzz(func(t *testing.T, limit uint64, raw string) {
		var out bytes.Buffer
		if err := CheckAllocationCapacity(t.Context(), limit, strings.NewReader(raw), &out); err != nil {
			if out.Len() != 0 {
				t.Fatal("invalid trace emitted a report")
			}
			return
		}
		var got capacityReport
		if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
			got.Version != schemaVersion || got.Rule != capacityRule || got.Evidence != evidenceKind ||
			got.MaxUnits != limit || got.UnknownObservations < 0 || got.OverLimitObservations < 0 ||
			got.UnknownObservations+got.OverLimitObservations > got.Observations ||
			(got.FirstViolationSequence == 0) != (got.OverLimitObservations == 0) || got.Outcome != got.verdict() {
			t.Fatalf("invalid capacity report (%v)", err)
		}
	})
}
