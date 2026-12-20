// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sapsnapshot

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"uuid"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	maxSnapshotBytes     = 1 << 20
	maxSnapshotDepth     = 24
	maxSnapshotRows      = 512
	singleEnvelopeMember = 1
	valueKey             = "value"
	guidKey              = "guid"
	globalAccountKey     = "globalAccountGUID"
	betaEnabledKey       = "betaEnabled"
	stateKey             = "state"
	stateOK              = "OK"
)

var (
	errScope    = errors.New("expected distinct canonical global account and subaccount UUIDs")
	errSnapshot = errors.New("invalid or mismatched SAP BTP subaccount snapshot")
)

func WriteBetaFeatures(ctx context.Context, globalAccount, subaccount string, in io.Reader, out io.Writer) error {
	if globalAccount == subaccount || !canonicalUUID(globalAccount) || !canonicalUUID(subaccount) {
		return errScope
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxSnapshotBytes, maxSnapshotDepth)
	if !ok {
		return errSnapshot
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	envelope, ok := snapshotjson.Object(raw, valueKey)
	if !ok || len(envelope) != singleEnvelopeMember || envelope[valueKey].Kind() != jsontext.KindBeginArray {
		return errSnapshot
	}
	betaEnabled, err := selectSubaccount(ctx, envelope[valueKey], globalAccount, subaccount)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, betaFeaturesReport(betaEnabled))
}

func selectSubaccount(ctx context.Context, rows jsontext.Value, expectedGlobal, expectedSub string) (bool, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(rows))
	if _, err := dec.ReadToken(); err != nil {
		return false, errSnapshot
	}
	seen := make(map[string]struct{})
	var selected subaccount
	for dec.PeekKind() != jsontext.KindEndArray {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if len(seen) >= maxSnapshotRows {
			return false, errSnapshot
		}
		raw, err := dec.ReadValue()
		if err != nil {
			return false, errSnapshot
		}
		row, ok := readSubaccount(raw, expectedGlobal)
		if !ok {
			return false, errSnapshot
		}
		if _, exists := seen[row.ID]; exists {
			return false, errSnapshot
		}
		seen[row.ID] = struct{}{}
		if row.ID == expectedSub {
			selected = row
		}
	}
	if selected.State != stateOK {
		return false, errSnapshot
	}
	return selected.BetaEnabled, nil
}

type subaccount struct {
	ID          string
	State       string
	BetaEnabled bool
}

func readSubaccount(raw jsontext.Value, expectedGlobal string) (subaccount, bool) {
	fields, ok := snapshotjson.Object(raw, guidKey, globalAccountKey, betaEnabledKey, stateKey)
	if !ok {
		return subaccount{}, false
	}
	id, idOK := snapshotjson.String(fields[guidKey])
	global, globalOK := snapshotjson.String(fields[globalAccountKey])
	state, stateValid := snapshotjson.String(fields[stateKey])
	if !idOK || !canonicalUUID(id) || id == expectedGlobal || !globalOK || global != expectedGlobal || !stateValid || state == "" {
		return subaccount{}, false
	}
	kind := fields[betaEnabledKey].Kind()
	if kind != jsontext.KindFalse && kind != jsontext.KindTrue {
		return subaccount{}, false
	}
	return subaccount{ID: id, State: state, BetaEnabled: kind == jsontext.KindTrue}, true
}

func canonicalUUID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil() && id.String() == value
}
